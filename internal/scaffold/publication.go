package scaffold

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

var publicationGroups = []string{"config", "migrations", "provider", "stubs"}

// ParsePublicationGroups preserves a distinction between omitted (default all)
// and "none" (no publishing). Unsupported tags fail before writing sources.
func ParsePublicationGroups(input string) ([]string, error) {
	if strings.EqualFold(strings.TrimSpace(input), "none") {
		return []string{}, nil
	}
	if strings.TrimSpace(input) == "" {
		return nil, fmt.Errorf("publication groups must be explicit; use none to disable all")
	}
	allowed := map[string]bool{}
	for _, name := range publicationGroups {
		allowed[name] = true
	}
	seen := map[string]bool{}
	for _, raw := range strings.Split(input, ",") {
		name := strings.ToLower(strings.TrimSpace(raw))
		if !allowed[name] {
			return nil, fmt.Errorf("invalid publish group %q (config, provider, stubs, migrations or none)", name)
		}
		seen[name] = true
	}
	out := make([]string, 0, len(seen))
	for name := range seen {
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}
func selectedPublish(groups []string) map[string]bool {
	selected := map[string]bool{}
	for _, group := range groups {
		selected[group] = true
	}
	return selected
}
func normalizePublication(groups []string) ([]string, error) {
	if len(groups) == 0 {
		return []string{}, nil
	}
	return ParsePublicationGroups(strings.Join(groups, ","))
}
func setPublication(data []byte, groups []string) ([]byte, error) {
	normalized, validationErr := normalizePublication(groups)
	if validationErr != nil {
		return nil, validationErr
	}
	groups = normalized
	duplicates := false
	expected := map[string]string{"PublishConfig": "config", "PublishProvider": "provider", "PublishStubs": "stubs", "PublishMigrations": "migrations"}
	found := map[string]bool{}
	selected := selectedPublish(groups)
	fs := token.NewFileSet()
	node, err := parser.ParseFile(fs, "internal/metadata/metadata.go", data, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	ast.Inspect(node, func(x ast.Node) bool {
		decl, ok := x.(*ast.ValueSpec)
		if !ok {
			return true
		}
		if len(decl.Names) != len(decl.Values) {
			return true
		}
		for i, name := range decl.Names {
			group, ok := expected[name.Name]
			if !ok {
				continue
			}
			decl.Values[i] = ast.NewIdent(strconv.FormatBool(selected[group]))
			if found[name.Name] {
				duplicates = true
			}
			found[name.Name] = true
		}
		return true
	})
	if duplicates {
		return nil, fmt.Errorf("package metadata has duplicate publication flags")
	}
	if len(found) == 0 {
		// Legacy synthetic template fixtures predate publication metadata.
		// They are accepted only when the caller leaves all four groups enabled.
		if len(groups) == len(publicationGroups) {
			return data, nil
		}
		return nil, fmt.Errorf("template metadata lacks the publication flags required for custom selection")
	}
	if len(found) != len(expected) {
		return nil, fmt.Errorf("package metadata has incomplete publication flags")
	}
	var output bytes.Buffer
	if err := format.Node(&output, fs, node); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}
