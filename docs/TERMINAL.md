# Terminal interaction contract

The author studio and package-consumer lifecycle commands share a per-session presentation layer. It uses Huh and Lipgloss, the libraries used by Goravel's native console, without replacing Goravel Artisan or changing its process-global theme.

## Presentation modes

`auto` enables the keyboard UI only for interactive input and output outside CI and `TERM=dumb`. `--ui=plain` selects a stable line-oriented form; `--accessible` has the same effect. `--ui=rich` on an unsuitable stream reports an error rather than opening an unrelated terminal. `NO_COLOR=1` and `--no-color` keep keyboard navigation but remove colour.

The rich presenter provides labelled text, choices, filterable checkbox lists, confirmation and compact review summaries. Arrow keys/Tab navigate, Space toggles, and Ctrl-C cancels. The plain presenter accepts numbered choices, comma-separated checkbox values and `:cancel`; it never emits cursor controls. Secret input is masked in rich mode; the plain presenter refuses to echo a secret. Current setup does not request credentials.

No colour or terminal state is set globally. Output is written to the command's configured streams. Terminal control characters in displayed values are sanitized. Width is bounded and resize/cancellation are exercised with a real pseudo-terminal on POSIX CI.

## Author studio

Identity → public metadata → family → delivery → optional components → native contracts → permitted publication groups → migration registration → source ownership → destination → validated preview → cancel/edit/apply.

For backwards compatibility, redirected legacy wizard transcripts keep their existing questions in auto mode. Use explicit `--ui=plain` for the full newer wizard, or `--yes` and flags for scripts. A noninteractive configure command emits JSON only; diagnostics go to stderr.

A preview runs the same validation as generation. A separate confirmation is required before mutation. Cancellation, EOF or an interrupted confirmation does not generate files. Source and destination safety checks are re-evaluated when applying.

## Consumer commands

From a consuming application, `<package>:publish --interactive` presents enabled resources and a per-file plan before confirmation. `--yes` suppresses questions for explicit automation; `--json` reports structured results without terminal UI. `--dry-run --json` is read-only. `--update` and `--force` are mutually exclusive.

`<package>:adopt` requires an interactive confirmation or `--yes` for a new ownership handover. Its summary explains the new directory, local module replacement, maintenance responsibility and licence retention. Subsequent adoption never overwrites the application's edits.

Native `package:install` remains a Goravel setup command. Application-owned delivery is an author-declared default and executes the same checked adoption plan during that explicit installation; it never runs at application boot.

## Verification

Unit tests cover environment policy, input validation, redirected streams, monochrome output, invalid choices, EOF, cancellation, previews and confirmation. `scripts/ci/terminal_smoke.py` builds the real configurator and drives keyboard selection, checkbox toggling, resizing and Ctrl-C in a pseudo-terminal. POSIX terminal tests are explicitly skipped on Windows, not reported as executed there. Go tests still cover the presenter logic on supported platforms.
