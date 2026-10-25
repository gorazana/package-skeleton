//go:build linux

package terminal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Bubble Tea's shutdown waits at most 500 ms for its input goroutine and then
// closes the cancel reader's internal pipe while that goroutine may still be
// reading it. Under a loaded race-detector run this upstream race fires
// intermittently in real-terminal tests. Go's race detector has no
// suppressions, so under -race these tests run in a child process whose race
// reports are logged instead of fatal; any race whose accesses reach code
// outside those libraries still fails the test.
const ptyChildEnv = "GORAZANA_PTY_CHILD"

var upstreamRacePackages = []string{"github.com/muesli/cancelreader.", "github.com/charmbracelet/bubbletea."}

// isolateLibraryRaces returns true when the test already ran in a child.
func isolateLibraryRaces(t *testing.T) bool {
	t.Helper()
	if !raceDetector || os.Getenv(ptyChildEnv) == "1" {
		return false
	}
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	logs := t.TempDir()
	child := exec.Command(executable, "-test.run=^"+t.Name()+"$", "-test.count=1", "-test.v")
	child.Env = append(os.Environ(), ptyChildEnv+"=1", "GORACE=halt_on_error=0 exitcode=0 log_path="+filepath.Join(logs, "race"))
	output, err := child.CombinedOutput()
	reports, _ := filepath.Glob(filepath.Join(logs, "race*"))
	// testing marks a test failed when a race was logged during it, even
	// with halt_on_error=0. Accept that only when it is the child's sole
	// failure and every logged race is upstream (checked below).
	if !strings.Contains(string(output), "--- PASS: "+t.Name()) && !(len(reports) > 0 && onlyRaceFailure(string(output), t.Name())) {
		t.Fatalf("child run failed: %v\n%s", err, output)
	}
	for _, name := range reports {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, report := range strings.Split(string(data), "WARNING: DATA RACE")[1:] {
			if !upstreamOnly(report) {
				t.Fatalf("data race outside the known upstream shutdown race:\n%s", report)
			}
			t.Logf("tolerated known upstream bubbletea/cancelreader shutdown race (input goroutine outlived the 500 ms wait)")
		}
	}
	return true
}

// onlyRaceFailure reports whether the child's single test failed for no
// reason other than the race detector's end-of-test check.
func onlyRaceFailure(output, name string) bool {
	if !strings.Contains(output, "--- FAIL: "+name) {
		return false
	}
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "", line == "FAIL", strings.HasPrefix(line, "=== RUN"), strings.HasPrefix(line, "--- FAIL: "+name+" "),
			strings.HasSuffix(line, "race detected during execution of test"):
		default:
			return false
		}
	}
	return true
}

// upstreamOnly reports whether the first non-standard-library frame of both
// racing accesses is inside the upstream terminal libraries.
func upstreamOnly(report string) bool {
	accesses := 0
	for _, section := range strings.Split(report, "\n\n") {
		lines := strings.Split(strings.TrimSpace(section), "\n")
		if len(lines) == 0 || !(strings.HasPrefix(lines[0], "Read at") || strings.HasPrefix(lines[0], "Write at") || strings.HasPrefix(lines[0], "Previous read at") || strings.HasPrefix(lines[0], "Previous write at")) {
			continue
		}
		accesses++
		owner := ""
		for _, frame := range lines[1:] {
			frame = strings.TrimSpace(frame)
			if strings.HasPrefix(frame, "/") || frame == "" {
				continue // source location lines
			}
			if first, _, nested := strings.Cut(frame, "/"); !nested || !strings.Contains(first, ".") {
				continue // standard library (no domain in the import path)
			}
			owner = frame
			break
		}
		upstream := false
		for _, prefix := range upstreamRacePackages {
			upstream = upstream || strings.HasPrefix(owner, prefix)
		}
		if !upstream {
			return false
		}
	}
	return accesses >= 2
}
