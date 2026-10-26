package installation

import (
	"fmt"
	"go/ast"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
)

func (h Host) validateResources() error {
	seen := map[string]bool{}
	for _, name := range h.Stubs {
		if name == "." || !fs.ValidPath(name) || strings.ContainsAny(name, "\\:\x00") {
			return fmt.Errorf("stub declaration must be a relative resource name without traversal: %q", name)
		}
		key := strings.ToLower(name)
		if seen[key] {
			return fmt.Errorf("duplicate stub declaration: %s", name)
		}
		seen[key] = true
	}
	types, files := map[string]bool{}, map[string]bool{}
	for _, migration := range h.Migrations {
		if !token.IsIdentifier(migration.Type) || !ast.IsExported(migration.Type) {
			return fmt.Errorf("migration declaration needs an exported Go type: %q", migration.Type)
		}
		name := filepath.Base(migration.File)
		if name == "." || name == ".." || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.ContainsAny(name, "\\:\x00") {
			return fmt.Errorf("migration declaration needs a Go source filename: %q", migration.File)
		}
		if _, err := relativeHostPath(h.root, migration.File); err != nil {
			return err
		}
		if types[migration.Type] || files[strings.ToLower(migration.File)] {
			return fmt.Errorf("duplicate migration declaration: %s (%s)", migration.Type, migration.File)
		}
		types[migration.Type], files[strings.ToLower(migration.File)] = true, true
	}
	return nil
}
