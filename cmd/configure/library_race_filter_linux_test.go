//go:build linux

package main

import "testing"

func TestRaceFilterToleratesOnlyTheUpstreamShutdownRace(t *testing.T) {
	access := func(kind, frame string) string {
		return kind + " at 0x00c000134b50 by goroutine 18:\n  os.(*File).Fd()\n      /go/src/os/file.go:726 +0x36\n  " + frame + "\n      /src/x.go:1 +0x1\n"
	}
	upstream := access("Read", "github.com/muesli/cancelreader.(*epollCancelReader).wait()") + "\n" +
		access("Previous write", "github.com/muesli/cancelreader.(*epollCancelReader).Close()")
	if !upstreamOnly(upstream) {
		t.Fatal("the known cancelreader shutdown race was not recognised")
	}
	ours := access("Read", "github.com/muesli/cancelreader.(*epollCancelReader).wait()") + "\n" +
		access("Previous write", "github.com/gorazana/package-skeleton/internal/terminal.(*UI).Form()")
	if upstreamOnly(ours) {
		t.Fatal("a race touching this module's code was tolerated")
	}
	if upstreamOnly(access("Read", "github.com/charmbracelet/bubbletea.readInputs()")) {
		t.Fatal("a report with a single access was tolerated")
	}

	raceOnly := "=== RUN   TestX\n    testing.go:1617: race detected during execution of test\n--- FAIL: TestX (0.02s)\nFAIL\n"
	if !onlyRaceFailure(raceOnly, "TestX") {
		t.Fatal("a failure caused only by the race detector was not recognised")
	}
	if onlyRaceFailure("=== RUN   TestX\n    studio_test.go:9: wrong answer\n"+raceOnly[len("=== RUN   TestX\n"):], "TestX") {
		t.Fatal("a real assertion failure was hidden behind a race")
	}
}
