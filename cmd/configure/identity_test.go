package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elcomware/goravel-package-skeleton/internal/scaffold"
)

func TestOwnerIsRequiredAndValidatedBeforeDerivingTheModule(t *testing.T) {
	source := wizardFixture(t)
	input := "\n../escape\n-leading\ntrailing-\ntwo--hyphens\n" + strings.Repeat("a", 40) + "\nacme\n" + strings.Repeat("\n", 5) + "y\n"
	code, stdout, stderr := runTranscript(t, nil, source, input)
	if code != 0 || !strings.Contains(stdout, "GitHub username or organization is required") || !strings.Contains(stdout, "GitHub username or organization must") {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	assertGenerated(t, source, "github.com/acme/goravel-example", "example", false)
}

func TestOwnerAndRepositoryEditsKeepDerivedIdentitiesCoherent(t *testing.T) {
	for _, tc := range []struct {
		name, owner, repository, module, identifier string
	}{
		{"owner", "final-team", "", "github.com/final-team/goravel-first", "first"},
		{"repository", "", "goravel-final", "github.com/acme/goravel-final", "final"},
		{"both", "final-team", "goravel-payment-tools", "github.com/final-team/goravel-payment-tools", "payment_tools"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := wizardFixture(t)
			input := "acme\ngoravel-first\n" + strings.Repeat("\n", 4) + "e\n" + tc.owner + "\n" + tc.repository + "\n" + strings.Repeat("\n", 4) + "y\n"
			code, stdout, stderr := runTranscript(t, nil, source, input)
			if code != 0 {
				t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
			}
			assertGenerated(t, source, tc.module, tc.identifier, false)
			if !strings.Contains(stdout, "Provider: "+tc.identifier+".ServiceProvider") {
				t.Fatalf("root provider identity was not updated: %s", stdout)
			}
			assertNoGeneratedFiles(t, source)
		})
	}
}

func TestExplicitIdentifierSurvivesRepositoryEdits(t *testing.T) {
	source := wizardFixture(t)
	input := "acme\ngoravel-first\ncustom_tools\n" + strings.Repeat("\n", 3) + "e\nnew-team\ngoravel-final\n" + strings.Repeat("\n", 4) + "y\n"
	code, stdout, stderr := runTranscript(t, nil, source, input)
	if code != 0 || !strings.Contains(stdout, "Facade: facades.CustomTools()") {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	assertGenerated(t, source, "github.com/new-team/goravel-final", "custom_tools", false)
}

func TestPartialIdentityFlagsAreEditableWithoutInteractiveFlag(t *testing.T) {
	for _, tc := range []struct {
		name, input, module, identifier, suggestion string
		args                                        []string
	}{
		{"owner only", strings.Repeat("\n", 6) + "y\n", "github.com/acme/goravel-example", "example", "GitHub username or organization [acme]", []string{"--owner", "acme"}},
		{"repository only", "acme\n" + strings.Repeat("\n", 5) + "y\n", "github.com/acme/goravel-parcel", "parcel", "Repository name [goravel-parcel]", []string{"--name", "goravel-parcel"}},
		{"both edited", "final-team\ngoravel-invoice\n" + strings.Repeat("\n", 4) + "y\n", "github.com/final-team/goravel-invoice", "invoice", "Repository name [goravel-parcel]", []string{"--owner", "acme", "--name", "goravel-parcel"}},
		{"package only", "acme\ngoravel-parcel\n" + strings.Repeat("\n", 4) + "y\n", "github.com/acme/goravel-parcel", "custom_tools", "Go package identifier [custom_tools]", []string{"--package", "custom_tools"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := wizardFixture(t)
			code, stdout, stderr := runTranscript(t, tc.args, source, tc.input)
			if code != 0 || !strings.Contains(stdout, tc.suggestion) || !strings.Contains(stdout, "Apply changes? [y/N/e]") {
				t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
			}
			assertGenerated(t, source, tc.module, tc.identifier, false)
		})
	}
}

func TestAdvancedModuleEditsDeriveTheIdentifierWithoutADuplicateRepositoryQuestion(t *testing.T) {
	source := wizardFixture(t)
	args := []string{"--module", "example.com/old/goravel-typo/v2"}
	input := "\n" + strings.Repeat("\n", 4) + "e\ncode.example.org/final-team/goravel-parcel/v2\n" + strings.Repeat("\n", 4) + "y\n"
	code, stdout, stderr := runTranscript(t, args, source, input)
	if code != 0 {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	if strings.Contains(stdout, "Repository name [") || strings.Contains(stdout, "GitHub username or organization") {
		t.Fatalf("advanced module flow asks for conflicting identities: %s", stdout)
	}
	assertGenerated(t, source, "code.example.org/final-team/goravel-parcel/v2", "parcel", false)
}

func TestYesInitializesWithValidatedIdentityAndReturnsJSON(t *testing.T) {
	for _, tc := range []struct {
		name, module, identifier string
		args                     []string
		copy, migrations         bool
	}{
		{"github defaults in place", "github.com/acme/goravel-parcel", "parcel", []string{"--yes", "--owner", "acme", "--name", "goravel-parcel"}, false, false},
		{"github repository resembles a major version", "github.com/acme/v2", "v2", []string{"--yes", "--owner", "acme", "--name", "v2"}, false, false},
		{"github module repository resembles a major version", "github.com/acme/v2", "v2", []string{"--yes", "--module", "github.com/acme/v2"}, false, false},
		{"custom host and major version", "code.example.org/team/goravel-payments/v2", "payments", []string{"--yes", "--module", "code.example.org/team/goravel-payments/v2"}, false, false},
		{"explicit identifier and copy", "github.com/acme/goravel-parcel", "parcel_tools", []string{"--yes", "--owner", "acme", "--name", "goravel-parcel", "--package", "parcel_tools", "--with-migrations"}, true, true},
		{"legacy identity with yes", "example.com/team/parcel", "parcel", []string{"--yes", "--in-place", "--module", "example.com/team/parcel", "--package", "parcel"}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := wizardFixture(t)
			before := snapshotTree(t, source)
			output := source
			args := append([]string{}, tc.args...)
			if tc.copy {
				output = filepath.Join(filepath.Dir(source), "created-package")
				args = append(args, "--output", output)
			}
			code, stdout, stderr := runTranscript(t, args, source, "")
			if code != 0 {
				t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
			}
			var result scaffold.Result
			if err := json.Unmarshal([]byte(stdout), &result); err != nil || result.Module != tc.module || result.Package != tc.identifier || result.InPlace == tc.copy || result.Output != output || result.DryRun {
				t.Fatalf("wrong JSON result: %+v, error=%v, output=%s", result, err, stdout)
			}
			assertGenerated(t, output, tc.module, tc.identifier, tc.migrations)
			if tc.copy {
				assertTreeUnchanged(t, source, before)
			}
		})
	}
}

func TestYesDryRunReturnsJSONWithoutChangingFiles(t *testing.T) {
	source := wizardFixture(t)
	before := snapshotTree(t, source)
	code, stdout, stderr := runTranscript(t, []string{"--yes", "--owner", "acme", "--name", "goravel-parcel", "--dry-run"}, source, "")
	var result scaffold.Result
	if code != 0 || json.Unmarshal([]byte(stdout), &result) != nil || !result.DryRun || !result.InPlace || len(result.Removed) == 0 {
		t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
	}
	assertTreeUnchanged(t, source, before)
	assertNoGeneratedFiles(t, source)
}

func TestInvalidOrConflictingIdentityFlagsNeverWrite(t *testing.T) {
	for _, tc := range []struct {
		name, message string
		args          []string
	}{
		{"yes needs identity", "--yes requires", []string{"--yes"}},
		{"yes needs owner", "--yes requires", []string{"--yes", "--name", "goravel-parcel"}},
		{"yes needs repository", "--yes requires", []string{"--yes", "--owner", "acme"}},
		{"invalid owner", "--owner", []string{"--yes", "--owner", "acme/escape", "--name", "goravel-parcel"}},
		{"invalid repository", "--name", []string{"--yes", "--owner", "acme", "--name", "../escape"}},
		{"module and owner", "--module cannot be combined", []string{"--module", "example.com/team/parcel", "--owner", "acme"}},
		{"module and repository", "--module cannot be combined", []string{"--module", "github.com/acme/parcel", "--name", "parcel"}},
		{"yes and interactive", "--yes and --interactive", []string{"--yes", "--interactive", "--owner", "acme", "--name", "parcel"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := wizardFixture(t)
			before := snapshotTree(t, source)
			code, stdout, stderr := runTranscript(t, tc.args, source, "")
			if code != 2 || !strings.Contains(stderr, tc.message) || strings.Contains(stdout, "Apply changes?") {
				t.Fatalf("exit=%d, error=%s, output=%s", code, stderr, stdout)
			}
			assertTreeUnchanged(t, source, before)
			assertNoGeneratedFiles(t, source)
		})
	}
}
