package installation_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
)

func TestSyncCarriesConfiguredProviderIntoPublishedWrapper(t *testing.T) {
	for _, layout := range []string{"modern", "legacy", "inline"} {
		t.Run(layout, func(t *testing.T) {
			fixtureLayout := layout
			if layout == "inline" {
				fixtureLayout = "modern"
			}
			host, root := fixture(t, fixtureLayout)
			file := filepath.Join(root, "bootstrap", "providers.go")
			if layout == "legacy" {
				file = filepath.Join(root, "config", "app.go")
			}
			if layout == "inline" {
				if err := os.Remove(file); err != nil {
					t.Fatal(err)
				}
				file = filepath.Join(root, "bootstrap", "app.go")
				input := strings.Replace(modernApp, "import (", "import (\n \"example.com/host/app/providers\"", 1)
				input = strings.Replace(input, ".WithProviders(Providers)", ".WithProviders(func() []contractsfoundation.ServiceProvider { return []contractsfoundation.ServiceProvider{&providers.AppServiceProvider{}} })", 1)
				write(t, file, input)
			}
			input := configuredProviderInput(read(t, file), `&ext.ServiceProvider{
				// Keep the application's callback and its import.
				Factory: callbacks.Factory,
			}`)
			write(t, file, input)
			write(t, host.ProviderFile, read(t, filepath.Join("..", "..", "resources", "publish", "provider.go.stub")))
			if err := host.Sync(false); err != nil {
				t.Fatal(err)
			}
			published := read(t, file)
			for _, want := range []string{"ServiceProvider: ext.ServiceProvider{", "Factory: callbacks.Factory", "Keep the application's callback and its import."} {
				if !strings.Contains(published, want) {
					t.Fatalf("publication lost %q:\n%s", want, published)
				}
			}
			assertCount(t, file, hostModule+"/app/providers", metadata.Provider, 1)
			if importAlias(t, file, hostModule+"/callbacks") != "callbacks" {
				t.Fatal("publication lost an import used by the callback")
			}
			if err := host.Sync(false); err != nil {
				t.Fatal(err)
			}
			if published != read(t, file) {
				t.Fatal("repeated publication rewrote the initializer")
			}
		})
	}
}

func TestSyncRestoresConfiguredRootWhenPublishedWrapperIsRemoved(t *testing.T) {
	host, root := fixture(t, "modern")
	file := filepath.Join(root, "bootstrap", "providers.go")
	input := configuredProviderInput(read(t, file), "&providers."+metadata.Provider+`{
		ServiceProvider: ext.ServiceProvider{
			// Keep this application callback.
			Factory: callbacks.Factory,
		},
	}`)
	write(t, file, input)
	if err := host.Sync(false); err != nil {
		t.Fatal(err)
	}
	output := read(t, file)
	assertCount(t, file, metadata.Module, "ServiceProvider", 1)
	assertCount(t, file, hostModule+"/app/providers", metadata.Provider, 0)
	for _, want := range []string{"Factory: callbacks.Factory", "Keep this application callback."} {
		if !strings.Contains(output, want) {
			t.Fatalf("fallback lost %q:\n%s", want, output)
		}
	}
	if err := host.Sync(false); err != nil {
		t.Fatal(err)
	}
	if output != read(t, file) {
		t.Fatal("repeated fallback rewrote the initializer")
	}
}

func TestSyncRejectsReplacementThatWouldDiscardProviderConfiguration(t *testing.T) {
	for _, fallback := range []bool{false, true} {
		t.Run(strconv.FormatBool(fallback), func(t *testing.T) {
			host, root := fixture(t, "modern")
			file := filepath.Join(root, "bootstrap", "providers.go")
			expression := "&ext.ServiceProvider{Factory: callbacks.Factory}"
			if fallback {
				expression = "&providers." + metadata.Provider + "{ServiceProvider: ext.ServiceProvider{Factory: callbacks.Factory}, Custom: applicationValue}"
			} else {
				write(t, host.ProviderFile, "package providers\ntype "+metadata.Provider+" struct{}\n")
			}
			input := configuredProviderInput(read(t, file), expression)
			write(t, file, input)
			for _, run := range []func() error{host.Validate, func() error { return host.Sync(false) }} {
				if err := run(); err == nil || !strings.Contains(err.Error(), "cannot preserve") {
					t.Fatalf("expected actionable configuration preservation error, got %v", err)
				}
				if read(t, file) != input {
					t.Fatal("failed preflight modified the application's bootstrap source")
				}
			}
		})
	}
}

func TestSyncDeduplicatesEquivalentProvidersWithoutLosingConfiguration(t *testing.T) {
	for _, expressions := range []string{
		"&ext.ServiceProvider{Factory: callbacks.Factory}, &ext.ServiceProvider{Factory: callbacks.Factory}",
		"&ext.ServiceProvider{}, &ext.ServiceProvider{Factory: callbacks.Factory}",
		"&ext.ServiceProvider{Factory: callbacks.Factory}, &ext.ServiceProvider{}",
		"&ext.ServiceProvider{Factory: callbacks.Factory}, &providers." + metadata.Provider + "{ServiceProvider: ext.ServiceProvider{}}",
		"&ext.ServiceProvider{Factory: func() { callbacks.Factory() }}, &ext.ServiceProvider{Factory: func() { /* Equivalent callback. */ callbacks.Factory() }}",
	} {
		t.Run(expressions, func(t *testing.T) {
			host, root := fixture(t, "modern")
			file := filepath.Join(root, "bootstrap", "providers.go")
			write(t, file, configuredProviderInput(read(t, file), expressions))
			if err := host.Sync(false); err != nil {
				t.Fatal(err)
			}
			assertCount(t, file, metadata.Module, "ServiceProvider", 1)
			if !strings.Contains(read(t, file), "Factory:") || !strings.Contains(read(t, file), "callbacks.Factory") {
				t.Fatalf("deduplication discarded configuration:\n%s", read(t, file))
			}
		})
	}
}

func TestSyncRejectsConflictingConfiguredProvidersBeforeWriting(t *testing.T) {
	for _, expression := range []string{
		"&ext.ServiceProvider{Factory: callbacks.Factory}, &ext.ServiceProvider{Factory: otherFactory}",
		"&ext.ServiceProvider{Factory: func() { callbacks.Factory() }}, &ext.ServiceProvider{Factory: func() { otherFactory() }}",
		"&ext.ServiceProvider{Factory: callbacks.Factory}, &providers." + metadata.Provider + "{ServiceProvider: ext.ServiceProvider{Factory: otherFactory}}",
	} {
		t.Run(expression, func(t *testing.T) {
			host, root := fixture(t, "modern")
			file := filepath.Join(root, "bootstrap", "providers.go")
			input := configuredProviderInput(read(t, file), expression)
			write(t, file, input)
			for _, run := range []func() error{host.Validate, func() error { return host.Sync(false) }} {
				if err := run(); err == nil || !strings.Contains(err.Error(), "conflicting configured") {
					t.Fatalf("expected conflict diagnostic, got %v", err)
				}
				if read(t, file) != input {
					t.Fatal("conflict detection changed application source")
				}
			}
		})
	}
}

func TestSyncPreservesNonNilRootWhenPublishedProviderEmbedsPointer(t *testing.T) {
	for _, fields := range []string{"", "Factory: callbacks.Factory"} {
		t.Run(fields, func(t *testing.T) {
			host, root := fixture(t, "modern")
			file := filepath.Join(root, "bootstrap", "providers.go")
			write(t, file, configuredProviderInput(read(t, file), "&ext.ServiceProvider{"+fields+"}"))
			stub := read(t, filepath.Join("..", "..", "resources", "publish", "provider.go.stub"))
			stub = strings.Replace(stub, "\n\t"+metadata.Name+".ServiceProvider\n", "\n\t*"+metadata.Name+".ServiceProvider\n", 1)
			write(t, host.ProviderFile, stub)
			if err := host.Sync(false); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(read(t, file), "ServiceProvider: &ext.ServiceProvider{") {
				t.Fatalf("publication changed a non-nil root provider into a nil embedding:\n%s", read(t, file))
			}
			if err := os.Remove(host.ProviderFile); err != nil {
				t.Fatal(err)
			}
			if err := host.Sync(false); err != nil {
				t.Fatal(err)
			}
			assertCount(t, file, metadata.Module, "ServiceProvider", 1)
			if !strings.Contains(read(t, file), "&ext.ServiceProvider{"+fields+"}") {
				t.Fatalf("pointer fallback lost the initializer:\n%s", read(t, file))
			}
		})
	}
}

func TestUninstallRemovesOnlyNewlyUnusedInitializerImports(t *testing.T) {
	for _, wrapper := range []bool{false, true} {
		t.Run(strconv.FormatBool(wrapper), func(t *testing.T) {
			host, root := fixture(t, "modern")
			file := filepath.Join(root, "bootstrap", "providers.go")
			expression := "&ext.ServiceProvider{Factory: callbacks.Factory}"
			if wrapper {
				expression = "&providers." + metadata.Provider + "{ServiceProvider: ext.ServiceProvider{Factory: callbacks.Factory}}"
			}
			input := configuredProviderInput(read(t, file), expression)
			input = strings.Replace(input, "import (", "import (\n \"time\"\n _ \"example.com/host/sideeffects\"", 1)
			input += "\n// Keep unrelated application code.\nvar Timeout = time.Second\n"
			write(t, file, input)
			for range 2 {
				if err := host.Uninstall(); err != nil {
					t.Fatal(err)
				}
			}
			for _, removed := range []string{metadata.Module, hostModule + "/callbacks"} {
				if importAlias(t, file, removed) != "" {
					t.Fatalf("uninstall left newly unused import %s:\n%s", removed, read(t, file))
				}
			}
			for _, retained := range []string{"time", hostModule + "/sideeffects", hostModule + "/app/providers"} {
				if importAlias(t, file, retained) == "" {
					t.Fatalf("uninstall removed unrelated import %s", retained)
				}
			}
			if !strings.Contains(read(t, file), "Keep unrelated application code.") {
				t.Fatal("uninstall lost unrelated comments")
			}
			assertCount(t, file, hostModule+"/app/providers", "AppServiceProvider", 1)
		})
	}
}

func configuredProviderInput(input, expression string) string {
	input = strings.Replace(input, "import (", "import (\n ext "+strconv.Quote(metadata.Module)+"\n \"example.com/host/callbacks\"", 1)
	return strings.Replace(input, "&providers.AppServiceProvider{}", "&providers.AppServiceProvider{}, "+expression, 1)
}
