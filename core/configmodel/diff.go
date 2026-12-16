package configmodel

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
)

// Diff returns changed JSON paths without exposing any old or new values.
// Secret-bearing fields are reported only by path.
func Diff(before, after Model) ([]string, error) {
	if err := before.Validate(); err != nil {
		return nil, err
	}
	if err := after.Validate(); err != nil {
		return nil, err
	}
	var a, b any
	ab, err := json.Marshal(before)
	if err != nil {
		return nil, err
	}
	bb, err := json.Marshal(after)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(ab, &a); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(bb, &b); err != nil {
		return nil, err
	}
	paths := make([]string, 0)
	compareJSON("", a, b, &paths)
	sort.Strings(paths)
	return paths, nil
}

func compareJSON(path string, a, b any, paths *[]string) {
	am, aok := a.(map[string]any)
	bm, bok := b.(map[string]any)
	if aok && bok {
		keys := map[string]struct{}{}
		for k := range am {
			keys[k] = struct{}{}
		}
		for k := range bm {
			keys[k] = struct{}{}
		}
		for k := range keys {
			next := path + "/" + strings.ReplaceAll(strings.ReplaceAll(k, "~", "~0"), "/", "~1")
			av, aexists := am[k]
			bv, bexists := bm[k]
			if !aexists || !bexists {
				*paths = append(*paths, next)
				continue
			}
			compareJSON(next, av, bv, paths)
		}
		return
	}
	if !reflect.DeepEqual(a, b) {
		*paths = append(*paths, path)
	}
}

// Redacted returns a copy suitable for logs and diagnostics. It must never be
// used as a replacement for the original configuration.
func (m Model) Redacted() Model {
	clone := m
	clone.Outbounds = append([]Outbound(nil), m.Outbounds...)
	for i := range clone.Outbounds {
		clone.Outbounds[i].UUID = redactValue(clone.Outbounds[i].UUID)
		clone.Outbounds[i].Password = redactValue(clone.Outbounds[i].Password)
		clone.Outbounds[i].Username = redactValue(clone.Outbounds[i].Username)
	}
	return clone
}

func redactValue(value string) string {
	if value == "" {
		return ""
	}
	return "[REDACTED]"
}
