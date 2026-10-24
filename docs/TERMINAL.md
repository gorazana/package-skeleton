# Terminal interaction contract

The author studio and package-consumer lifecycle commands share a per-session presentation layer. It uses Huh and Lipgloss, the libraries used by Goravel's native console, without replacing Goravel Artisan or changing its process-global theme.

## Presentation modes

`auto` enables the keyboard UI only for interactive input and output outside CI and `TERM=dumb`. `--ui=plain` selects a stable line-oriented form; `--accessible` has the same effect. `--ui=rich` on an unsuitable stream reports an error rather than opening an unrelated terminal. `NO_COLOR=1` and `--no-color` keep keyboard navigation but remove colour.

The rich presenter provides labelled text, choices, filterable checkbox lists, confirmation and compact review summaries. Arrow keys/Tab navigate, Space toggles, and Ctrl-C cancels. The plain presenter accepts numbered choices, comma-separated checkbox values and `:cancel`; it never emits cursor controls. Secret input is masked in rich mode; the plain presenter refuses to echo a secret. Current setup does not request credentials.

No colour or terminal state is set globally. Output is written to the command's configured streams. Terminal control characters in displayed values are sanitized. Width is bounded and resize/cancellation are exercised with a real pseudo-terminal on POSIX CI.

## Author studio

The studio opens with a separated banner so it is not confused with earlier terminal output (for example `git clone` progress). It then asks four steps, each question carrying a one-line, plain-language explanation and, where useful, a "choose X if unsure" default:

1. **Name your package** — GitHub account/organization and package name (together they form the import path; nothing is created on GitHub).
2. **Describe it** — Go package name, one-line description, author.
3. **Choose what you are building** — the package type, how apps install it, which example code to include, which Goravel services it uses, which files apps may copy and customise, the example database table, and whether apps may take over the code.
4. **Where it is created** — this folder (in place) or a new folder.

A summary ("Please check your choices") follows; nothing is written until **Create the package** is chosen. The default choice is **Cancel and exit**.

| Package type (value) | What it is for |
| --- | --- |
| Goravel package (`framework`, recommended) | Adds a feature to Goravel apps: settings, routes, database tables and commands, plus a test app. |
| Plain Go library (`library`) | Reusable Go code that works in any Go project; it does not need Goravel. |
| Web API (`api`) | HTTP endpoints (routes, controllers, input validation); no database example. |
| Business module (`domain`) | A complete feature such as billing or inventory: services, routes and database tables. |
| Admin panel backend (`admin`) | Like a business module, with a place reserved for admin screens added later. |
| Service connector (`adapter`) | Connects Goravel to an outside service; starts with no examples. |
| Developer tool (`tool`) | Artisan console commands for developers; no routes or database. |

| Installation style (value) | Meaning |
| --- | --- |
| Go dependency, apps may copy chosen files (`hybrid`, recommended) | Installed and updated with `go get`; apps may copy files such as settings to customise them. |
| Go dependency only (`embedded`) | Installed and updated with `go get`; nothing is copied into the app. |
| Copy all the code into each app (`application-owned`) | Installing gives the app its own editable copy; updates are then the app's responsibility. |

In rich mode each choice's explanation is shown beside it (`Name — explanation`); in plain mode it is printed on the line below. The flag values (`--family`, `--delivery`, `--components`, `--publish`, `--native`) are unchanged.

For backwards compatibility, redirected legacy wizard transcripts keep their existing questions in auto mode. Use explicit `--ui=plain` for the full newer wizard, or `--yes` and flags for scripts. A noninteractive configure command emits JSON only; diagnostics go to stderr.

A preview runs the same validation as generation. A separate confirmation is required before mutation. Cancellation, EOF or an interrupted confirmation does not generate files. Source and destination safety checks are re-evaluated when applying.

## Consumer commands

From a consuming application, `<package>:publish --interactive` presents enabled resources and a per-file plan before confirmation. `--yes` suppresses questions for explicit automation; `--json` reports structured results without terminal UI. `--dry-run --json` is read-only. `--update` and `--force` are mutually exclusive.

`<package>:adopt` requires an interactive confirmation or `--yes` for a new ownership handover. Its summary explains the new directory, local module replacement, maintenance responsibility and licence retention. Subsequent adoption never overwrites the application's edits.

Native `package:install` remains a Goravel setup command. Application-owned delivery is an author-declared default and executes the same checked adoption plan during that explicit installation; it never runs at application boot.

## Verification

Unit tests cover environment policy, input validation, redirected streams, monochrome output, invalid choices, EOF, cancellation, previews and confirmation. `scripts/ci/terminal_smoke.py` builds the real configurator and drives keyboard selection, checkbox toggling, resizing and Ctrl-C in a pseudo-terminal. POSIX terminal tests are explicitly skipped on Windows, not reported as executed there. Go tests still cover the presenter logic on supported platforms.
