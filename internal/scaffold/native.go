package scaffold

import (
 "fmt"
 "sort"
 "strings"

 "github.com/goravel/framework/contracts/binding"
)

func NativeContracts(names []string) ([]string, error) {
 allowed := map[string]bool{}
 // Goravel owns the authoritative list of available native bindings.
 // The facade names correspond to binding keys after the goravel. prefix.
 for key := range binding.Bindings {
  name := strings.TrimPrefix(key, "goravel.")
  allowed[name] = true
 }
 seen := map[string]bool{}
 out := []string{}
 for _, name := range names {
  name = strings.ToLower(strings.TrimSpace(name))
  if !allowed[name] { return nil, fmt.Errorf("unknown native Goravel contract %q", name) }
  if seen[name] { continue }
  seen[name] = true
  out = append(out, name)
 }
 sort.Strings(out)
 return out, nil
}

func ParseNativeContracts(value string) ([]string, error) {
 if strings.TrimSpace(value)=="" { return []string{}, nil }
 return NativeContracts(strings.Split(value, ","))
}
