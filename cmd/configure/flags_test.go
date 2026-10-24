package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInvalidSelectionFlagsFailBeforeAnyQuestion(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--components", "http,queue"}, "unknown component"},
		{[]string{"--publish", "secrets"}, "invalid publish group"},
		{[]string{"--native", "cache,teleport"}, "unknown native Goravel contract"},
		{[]string{"--ui", "fancy"}, "--ui must be auto, rich or plain"},
		{[]string{"--ui", "rich"}, "rich terminal mode requires interactive input/output"},
		{[]string{"--in-place", "--output", "x"}, "cannot be used together"},
		{[]string{"--yes", "--interactive"}, "cannot be used together"},
		{[]string{"--module", "example.com/a/b", "--owner", "a"}, "--module cannot be combined"},
		{[]string{"--owner", "-bad-"}, "--owner"},
		{[]string{"--name", "bad/name"}, "--name"},
		{[]string{"--yes"}, "--yes requires --owner and --name"},
	} {
		var stdout, stderr bytes.Buffer
		code := runWithInput(tc.args, repositoryRoot(t), strings.NewReader(""), &stdout, &stderr)
		if code != 2 || !strings.Contains(stderr.String(), tc.want) || stdout.Len() != 0 {
			t.Errorf("%v: exit %d, stderr %q, stdout %q", tc.args, code, stderr.String(), stdout.String())
		}
	}
}

func TestScriptedSelectionsReachTheGenerator(t *testing.T) {
	var stdout, stderr bytes.Buffer
	args := []string{"--yes", "--dry-run", "--owner", "acme", "--name", "goravel-media", "--components", "http", "--publish", "config,stubs", "--native", "cache,log", "--family", "api", "--output", filepath.Join(tempDir(t), "media")}
	if code := runWithInput(args, repositoryRoot(t), strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	var result struct {
		Module     string   `json:"module"`
		Package    string   `json:"package"`
		Components []string `json:"selected_components"`
		Publish    []string `json:"publish_groups"`
		Native     []string `json:"native_contracts"`
		Family     string   `json:"family"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Module != "github.com/acme/goravel-media" || result.Package != "media" || strings.Join(result.Components, ",") != "http" ||
		strings.Join(result.Publish, ",") != "config,stubs" || strings.Join(result.Native, ",") != "cache,log" || result.Family != "api" {
		t.Fatalf("selection lost: %+v", result)
	}
	stdout.Reset()
	stderr.Reset()
	code := runWithInput([]string{"--yes", "--dry-run", "--module", "example.com/team/billing/v3"}, repositoryRoot(t), strings.NewReader(""), &stdout, &stderr)
	if code != 0 || !strings.Contains(stdout.String(), `"package": "billing"`) {
		t.Fatalf("custom module identity: %d %s %s", code, stdout.String(), stderr.String())
	}
}

func TestScriptedGeneratorAndOutputErrorsAreReported(t *testing.T) {
	var stderr bytes.Buffer
	// "main" is a valid identifier shape but reserved by Go.
	code := runWithInput([]string{"--yes", "--dry-run", "--owner", "acme", "--name", "x", "--package", "main"}, repositoryRoot(t), strings.NewReader(""), &bytes.Buffer{}, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "reserved") {
		t.Fatalf("generator error: %d %s", code, stderr.String())
	}
	stderr.Reset()
	code = runWithInput([]string{"--yes", "--dry-run", "--owner", "acme", "--name", "x"}, repositoryRoot(t), strings.NewReader(""), brokenOutput{}, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "write result") {
		t.Fatalf("output error: %d %s", code, stderr.String())
	}
}

func TestWizardAsksForProfileWhenAFamilyIsPreselected(t *testing.T) {
	source := repositoryRoot(t)
	t.Chdir(source)
	var stdout, stderr bytes.Buffer
	// owner, repository, package, description, author, family, delivery,
	// migrations, then confirm the preview.
	input := lines("acme", "parcel", "", "", "", "API", "Embedded", "", "y")
	code := runWithInput([]string{"--dry-run", "--family", "domain"}, source, strings.NewReader(input), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d: %s\n%s", code, stderr.String(), stdout.String())
	}
	for _, want := range []string{"Package family (library/framework/api/admin/domain/adapter/tool) [domain]", "Delivery (embedded/hybrid/application-owned) [hybrid]", "Family: api", "Delivery: embedded", "Dry run complete"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestErrorsAreOnlyColouredOnCharacterDevices(t *testing.T) {
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	if !characterDevice(null) || characterDevice(writer) || characterDevice(&bytes.Buffer{}) {
		t.Fatal("character device detection is wrong")
	}
	closed, _ := os.Open(os.DevNull)
	closed.Close()
	if characterDevice(closed) {
		t.Fatal("closed file treated as a device")
	}
	if emphasize("x", "31", true) != "\x1b[31mx\x1b[0m" || emphasize("x", "31", false) != "x" {
		t.Fatal("emphasis")
	}
}
