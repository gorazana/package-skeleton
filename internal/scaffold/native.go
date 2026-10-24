package scaffold

import (
	"fmt"
	"sort"
	"strings"
)

func NativeContracts(names []string) ([]string, error) {
	allowed := map[string]bool{
		"config": true, "log": true, "cache": true, "auth": true,
		"gate": true, "orm": true, "event": true, "queue": true,
		"storage": true, "schedule": true, "mail": true,
		"validation": true, "route": true, "hash": true, "crypt": true,
	}
	seen := map[string]bool{}
	out := []string{}
	for _, name := range names {
		name = strings.ToLower(strings.TrimSpace(name))
		if !allowed[name] {
			return nil, fmt.Errorf("unknown native Goravel contract %q", name)
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

func ParseNativeContracts(value string) ([]string, error) {
	if strings.TrimSpace(value) == "" {
		return []string{}, nil
	}
	return NativeContracts(strings.Split(value, ","))
}
