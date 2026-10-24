package scaffold

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"testing"
)

func TestPublicationGroupSelection(t *testing.T) {
	groups, err := ParsePublicationGroups("stubs, provider,config,provider")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(groups, []string{"config", "provider", "stubs"}) {
		t.Fatalf("unexpected groups %v", groups)
	}
	none, err := ParsePublicationGroups("none")
	if err != nil || len(none) != 0 {
		t.Fatalf("none selection: %v %v", none, err)
	}
	for _, bad := range []string{"", "config,,stubs", "auth", "migrations,invalid"} {
		if _, err := ParsePublicationGroups(bad); err == nil {
			t.Errorf("accepted invalid publish selection %q", bad)
		}
	}
}

func TestPublicationMetadataIsGeneratedPerPackage(t *testing.T) {
	source := []byte("package metadata\nconst (\n PublishConfig = true\n PublishProvider = true\n PublishStubs = true\n PublishMigrations = true\n)\n")
	generated, err := setPublication(source, []string{"config", "stubs"})
	if err != nil {
		t.Fatal(err)
	}
	parsed, parseErr := parser.ParseFile(token.NewFileSet(), "metadata.go", generated, 0)
	if parseErr != nil {
		t.Fatal(parseErr)
	}
	want := map[string]string{"PublishConfig": "true", "PublishProvider": "false", "PublishStubs": "true", "PublishMigrations": "false"}
	ast.Inspect(parsed, func(node ast.Node) bool {
		values, ok := node.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, name := range values.Names {
			expected, ok := want[name.Name]
			if !ok {
				continue
			}
			actual, ok := values.Values[i].(*ast.Ident)
			if !ok || actual.Name != expected {
				t.Errorf("%s was not set to %s", name.Name, expected)
			}
			delete(want, name.Name)
		}
		return true
	})
	if len(want) != 0 {
		t.Fatalf("missing publication flags %v", want)
	}
	if _, err := setPublication([]byte("package metadata\n"), nil); err == nil {
		t.Fatal("missing flags should fail")
	}
}

func TestPublicationRejectsInvalidMetadataSelection(t *testing.T) {
	for _, groups := range [][]string{{"invalid"}, {"config", "provider", "stubs", "invalid"}} {
		if _, err := setPublication([]byte("package metadata\n"), groups); err == nil {
			t.Fatalf("accepted invalid groups %v", groups)
		}
	}
	duplicate := []byte("package metadata\nconst(PublishConfig=true;PublishProvider=true;PublishStubs=true;PublishMigrations=true)\nconst PublishConfig=false\n")
	if _, err := setPublication(duplicate, []string{"config"}); err == nil {
		t.Fatal("duplicate publication constants accepted")
	}
}
