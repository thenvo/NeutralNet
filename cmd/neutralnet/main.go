package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/thenvo/NeutralNet/core/configstore"
	"github.com/thenvo/NeutralNet/core/controlapi"
	"github.com/thenvo/NeutralNet/core/health"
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

	api := controlapi.New(manager, os.Getenv("NEUTRALNET_API_TOKEN"), map[string]controlapi.CoreConfig{
		"mihomo": {
			Adapter: mihomo.Adapter{},
			Binary:  os.Getenv("NEUTRALNET_MIHOMO_BINARY"),
			Config:  os.Getenv("NEUTRALNET_MIHOMO_CONFIG"),
		},
		"sing-box": {
			Adapter: singbox.Adapter{},
			Binary:  os.Getenv("NEUTRALNET_SINGBOX_BINARY"),
			Config:  os.Getenv("NEUTRALNET_SINGBOX_CONFIG"),
		},
	})
	api.SetConfigStore(configStore)

	mux := http.NewServeMux()
	health.RegisterRoutes(mux)
	api.RegisterRoutes(mux)

	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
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
