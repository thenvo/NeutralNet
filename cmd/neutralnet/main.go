package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/thenvo/NeutralNet/core/configstore"
	"github.com/thenvo/NeutralNet/core/controlapi"
	"github.com/thenvo/NeutralNet/core/engine"
	"github.com/thenvo/NeutralNet/core/health"
	"github.com/thenvo/NeutralNet/core/node"
	"github.com/thenvo/NeutralNet/core/process"
	"github.com/thenvo/NeutralNet/engine/mihomo"
	"github.com/thenvo/NeutralNet/engine/singbox"
)

func main() {
	addr := envOrDefault("NEUTRALNET_LISTEN_ADDR", "127.0.0.1:17890")
	if err := requireLoopbackAddress(addr); err != nil {
		log.Fatalf("unsafe listen address: %v", err)
	}

	manager := process.NewManager(os.Stderr)
	configRoot := strings.TrimSpace(os.Getenv("NEUTRALNET_CONFIG_DIR"))
	if configRoot == "" {
		userConfigDir, err := os.UserConfigDir()
		if err != nil {
			log.Fatalf("resolve user config directory: %v", err)
		}
		configRoot = filepath.Join(userConfigDir, "NeutralNet", "configs")
	}
	configStore, err := configstore.New(configRoot)
	if err != nil {
		log.Fatalf("initialize configuration storage: %v", err)
	}

	mihomoAdapter := mihomo.Adapter{}
	singboxAdapter := singbox.Adapter{}
	mihomoBinary := strings.TrimSpace(os.Getenv("NEUTRALNET_MIHOMO_BINARY"))
	singboxBinary := strings.TrimSpace(os.Getenv("NEUTRALNET_SINGBOX_BINARY"))
	mihomoConfig, err := initializeManagedConfig(configStore, "mihomo", mihomoAdapter, mihomoBinary, os.Getenv("NEUTRALNET_MIHOMO_CONFIG"))
	if err != nil {
		log.Fatalf("initialize Mihomo config: %v", err)
	}
	singboxConfig, err := initializeManagedConfig(configStore, "sing-box", singboxAdapter, singboxBinary, os.Getenv("NEUTRALNET_SINGBOX_CONFIG"))
	if err != nil {
		log.Fatalf("initialize sing-box config: %v", err)
	}

	api := controlapi.New(manager, os.Getenv("NEUTRALNET_API_TOKEN"), map[string]controlapi.CoreConfig{
		"mihomo":   {Adapter: mihomoAdapter, Binary: mihomoBinary, Config: mihomoConfig},
		"sing-box": {Adapter: singboxAdapter, Binary: singboxBinary, Config: singboxConfig},
	})
	api.SetConfigStore(configStore)
	nodeManager := node.NewManager(3 * time.Second)

	mux := http.NewServeMux()
	health.RegisterRoutes(mux)
	api.RegisterRoutes(mux)
	api.RegisterSchemaRoutes(mux)
	api.RegisterNodeRoutes(mux, nodeManager)

	server := &http.Server{
		Addr: addr, Handler: mux,
		ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("NeutralNet development service listening on %s", addr)
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	select {
	case <-ctx.Done():
	case err := <-serverErr:
		if err != nil {
			log.Printf("HTTP server failed: %v", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful HTTP shutdown failed: %v", err)
	}
	if err := manager.Stop(shutdownCtx); err != nil {
		log.Printf("proxy core shutdown failed: %v", err)
	}
}

// initializeManagedConfig migrates an operator-provided config into managed
// storage on first startup, then returns the path used by the process manager.
func initializeManagedConfig(store *configstore.Manager, name string, adapter engine.Adapter, binaryPath, sourcePath string) (string, error) {
	activePath, err := store.ActivePath(name)
	if err != nil {
		return "", err
	}
	if _, err := store.Load(name); err == nil {
		return activePath, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}

	sourcePath = strings.TrimSpace(sourcePath)
	if sourcePath == "" {
		return activePath, nil
	}
	if binaryPath == "" {
		return "", errors.New("core binary path is required to validate the initial config")
	}
	content, err := os.ReadFile(sourcePath)
	if err != nil {
		return "", err
	}
	validator := func(path string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return adapter.Validate(ctx, binaryPath, path)
	}
	if _, err := store.Save(name, content, validator); err != nil {
		return "", err
	}
	return activePath, nil
}

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func requireLoopbackAddress(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if strings.EqualFold(host, "localhost") {
		return nil
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return errors.New("NeutralNet control API must bind to a loopback address")
	}
	return nil
}
