package scaffold

import (
	"fmt"
	"sort"
	"strings"

	"github.com/goravel/framework/contracts/binding"
)

// NativeCapability describes a service the exact Goravel version makes
// available. Selecting it declares a host dependency, never installs a driver.
type NativeCapability struct {
	Name        string
	Description string
}

// NativeCatalogue derives choices from Goravel itself, including new framework
// capabilities without a second hardcoded registry in the package generator.
func NativeCatalogue() []NativeCapability {
	out := make([]NativeCapability, 0, len(binding.Bindings))
	for key, info := range binding.Bindings {
		if !strings.HasPrefix(key, "goravel.") {
			continue
		}
		out = append(out, NativeCapability{Name: strings.TrimPrefix(key, "goravel."), Description: info.Description})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func NativeContracts(names []string) ([]string, error) {
	allowed := map[string]bool{}
	for _, item := range NativeCatalogue() {
		allowed[item.Name] = true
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
