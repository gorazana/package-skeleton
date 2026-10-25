# Terminal clarity implementation plan

Goal: Apply the approved copy and layout proposal across configure, publish and adopt.
Architecture: Keep the existing Huh forms, question order, defaults and validation. Shorten trusted copy; wrap terminal banners and summaries without truncating paths or escaping controls less strictly.

- [x] Add regression coverage for narrow summaries and explicit migration/removal review information; observe failures.
- [x] Shorten configure hints and menu explanations; separate review display names from menu recommendations and internal IDs. Correct mode-specific cancellation guidance.
- [x] Make shared banners and summaries fit terminal width, including Unicode and long unbroken paths. Keep plain output free of decoration and controls.
- [x] Remove duplicated checkbox keyboard help. Align publish/adopt explanations and legacy wizard safety wording without changing routing.
- [x] Update transcript and PTY expectations; run focused tests, affected-package race tests, vet and PTY smoke at multiple terminal sizes.

Constraints: No dependency upgrades, no dynamic-description callbacks, no changed confirmation defaults, no wizard consolidation, no truncating filesystem paths.
Review focus: Unicode cell widths; terminal controls; broken output writers; no-write cancellation/preview; migration enablement versus execution.

## Additional findings and validation

- Exact path preservation: word wrapping drops whitespace at boundaries. Summary values now hard-wrap with whitespace preserved; a regression reconstructs the original Unicode path including repeated spaces.
- Huh automatically enables its context-unaware accessible scanner under TERM=dumb. Explicitly disable that fallback after Rich policy resolution; plain/accessibility routing remains owned by terminal.Resolve. Existing blocked-read cancellation test and a new explicit-policy test cover this.
- Destination and creation mode use separate review rows so paths do not mix with prose.
- Focused terminal/configure/command suites pass. Formatting, go vet, go mod tidy -diff and PTY smoke at 62, 80 and 100 columns pass. Independent review found no remaining important issues. Full root race suite was exercised, then stopped because it includes generated coverage/consumer matrices outside this terminal change. Final race verification is scoped to configure, console commands and terminal packages.

Final affected-package race result: `GOFLAGS=-p=1 go test -race -parallel=2 -timeout=10m -count=1 ./cmd/configure ./core/console/commands ./internal/terminal` passed all three packages. Full repository race verification remains incomplete.
