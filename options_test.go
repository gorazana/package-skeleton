package skeleton

import (
	"path/filepath"
	"testing"

	"github.com/goravel/framework/config"
)

func testConfig(t *testing.T, values map[string]any) *config.Application {
	t.Helper()
	t.Setenv("APP_KEY", "01234567890123456789012345678901")
	c := config.NewApplication(filepath.Join(t.TempDir(), "absent.env"))
	c.Add("skeleton", values)
	return c
}

func TestPartialConfigOverridesPreserveDefaults(t *testing.T) {
	opts, err := LoadOptions(testConfig(t, map[string]any{"greeting": "Bonjour"}))
	if err != nil {
		t.Fatal(err)
	}
	if opts.Greeting != "Bonjour" || !opts.Enabled || !opts.CommandsEnabled || opts.DefaultName != "Goravel" {
		t.Fatalf("partial configuration discarded defaults: %+v", opts)
	}
}

func TestExplicitFalseAndEmptyConfigArePreserved(t *testing.T) {
	opts, err := LoadOptions(testConfig(t, map[string]any{
		"enabled": false, "greeting": "", "commands": map[string]any{"enabled": false},
	}))
	if err != nil {
		t.Fatal(err)
	}
	if opts.Enabled || opts.CommandsEnabled || opts.Greeting != "" {
		t.Fatalf("explicit values lost: %+v", opts)
	}
}

func TestConfigRejectsInvalidCommandPrefixAndNameLimit(t *testing.T) {
	for _, values := range []map[string]any{
		{"commands": map[string]any{"prefix": "bad prefix"}},
		{"max_name_length": 0},
		{"resources": map[string]any{"greeting_stub": "../outside"}},
	} {
		if _, err := LoadOptions(testConfig(t, values)); err == nil {
			t.Fatalf("accepted invalid config: %#v", values)
		}
	}
}

func TestMissingConfigUsesPackageDefaults(t *testing.T) {
	opts, err := LoadOptions(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.Greeting != "Hello" || opts.CommandPrefix != "skeleton" || opts.GreetingStub != "greeting.stub" {
		t.Fatalf("unexpected defaults: %+v", opts)
	}
}
