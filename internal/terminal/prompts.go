package terminal

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/x/ansi"
	"golang.org/x/term"
)

var ErrCancelled = errors.New("interaction cancelled")

// Option is one choice. Help is an optional plain-language explanation shown
// beside the choice in both plain and rich modes.
type Option struct{ Label, Value, Help string }
type Row struct{ Label, Value string }

// UI is one exclusive interaction session. It owns its input buffer and theme;
// it never changes Goravel's global theme, process streams or colour profile.
// Callers collect and validate answers before performing any filesystem writes.
type UI struct {
	input  io.Reader
	output io.Writer
	reader *bufio.Reader
	policy Policy
	hint   string
}

// WithHint returns a view of the session whose next question carries a short
// explanation for people who have not used the package before. The input
// buffer is shared, so answers already typed are never lost.
func (u *UI) WithHint(text string) *UI {
	copied := *u
	copied.hint = text
	return &copied
}

// Banner starts a section on a fresh line, visually separated from whatever
// the terminal printed before (for example git clone progress).
func (u *UI) Banner(title string, lines ...string) error {
	rule := ""
	if u.policy.Mode == Rich {
		rule = strings.Repeat("─", min(64, u.outputWidth()))
	}
	parts := []string{""}
	if rule != "" {
		parts = append(parts, rule)
	}
	if u.policy.Mode == Rich {
		parts = append(parts, Theme(u.policy.Color).Group.Title.Render(wrapText(SafeText(title), u.outputWidth(), "  ")))
	} else {
		parts = append(parts, wrapText(SafeText(title), u.outputWidth(), ""))
	}
	for _, line := range lines {
		parts = append(parts, wrapText(SafeText(line), u.outputWidth(), "  "))
	}
	if rule != "" {
		parts = append(parts, rule)
	}
	_, err := fmt.Fprintln(u.output, strings.Join(parts, "\n")+"\n")
	return err
}

// explain prints the hint in plain mode, separated from the previous answer.
func (u *UI) explain() error {
	if u.hint == "" {
		return nil
	}
	_, err := fmt.Fprintln(u.output, "\n"+wrapText(safeLines(u.hint), u.outputWidth(), ""))
	return err
}

// safeLines keeps intentional line breaks in trusted explanations while still
// escaping any other control characters inside each line.
func safeLines(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = SafeText(line)
	}
	return strings.Join(lines, "\n")
}

func New(input io.Reader, output io.Writer, policy Policy) *UI {
	if input == nil {
		input = os.Stdin
	}
	if output == nil {
		output = os.Stdout
	}
	return &UI{input: input, output: output, reader: bufio.NewReader(input), policy: policy}
}

// Detect examines real terminal file descriptors. A character device such as
// /dev/null is not a terminal and must not start a cursor-driven form.
func Detect(input io.Reader, output io.Writer, accessible bool) Environment {
	isTTY := func(value any) bool { f, ok := value.(*os.File); return ok && term.IsTerminal(int(f.Fd())) }
	_, noColor := os.LookupEnv("NO_COLOR")
	ci := strings.ToLower(os.Getenv("CI"))
	return Environment{InputTTY: isTTY(input), OutputTTY: isTTY(output), Term: os.Getenv("TERM"), CI: ci != "" && ci != "false" && ci != "0", NoColor: noColor, Accessible: accessible}
}

// SafeText prevents paths, labels and diagnostics from injecting terminal
// control sequences. Ordinary Unicode and spaces remain readable.
func SafeText(value string) string {
	if strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return strconv.Quote(value)
	}
	return value
}

func (u *UI) Mode() Mode { return u.policy.Mode }

func (u *UI) Line(value string) error { _, err := fmt.Fprintln(u.output, SafeText(value)); return err }

func (u *UI) Summary(title string, rows []Row) error {
	if err := u.Line(""); err != nil {
		return err
	}
	if u.policy.Mode == Rich {
		if _, err := fmt.Fprintln(u.output, Theme(u.policy.Color).Group.Title.Render(wrapText(SafeText(title), u.outputWidth(), ""))); err != nil {
			return err
		}
	} else if _, err := fmt.Fprintln(u.output, wrapText(SafeText(title), u.outputWidth(), "")); err != nil {
		return err
	}
	_, err := io.WriteString(u.output, summaryRows(rows, u.outputWidth()))
	return err
}

// outputWidth is read for each block so summaries follow terminal resizing.
// Redirected output uses a readable width without consulting unrelated TTYs.
func (u *UI) outputWidth() int {
	if output, ok := u.output.(*os.File); ok {
		if width, _, err := term.GetSize(int(output.Fd())); err == nil && width > 8 {
			return min(88, width-2)
		}
	}
	return 88
}

func wrapText(text string, width int, indent string) string {
	return indent + strings.ReplaceAll(ansi.Wrap(text, max(1, width-ansi.StringWidth(indent)), ""), "\n", "\n"+indent)
}

// summaryRows keeps short rows aligned and places long values on their own
// indented lines. Paths are wrapped, never truncated or interpreted as commands.
func summaryRows(rows []Row, width int) string {
	labelWidth := 0
	for _, row := range rows {
		labelWidth = max(labelWidth, ansi.StringWidth(SafeText(row.Label)))
	}
	var text strings.Builder
	for _, row := range rows {
		label, value := SafeText(row.Label), SafeText(row.Value)
		padding := strings.Repeat(" ", labelWidth-ansi.StringWidth(label)+2)
		if 2+labelWidth+2+ansi.StringWidth(value) <= width {
			fmt.Fprintf(&text, "  %s%s%s\n", label, padding, value)
		} else {
			text.WriteString(wrapText(label, width, "  ") + "\n")
			// Values may be filesystem paths: preserve every space at a wrap.
			wrapped := ansi.Hardwrap(value, max(1, width-4), true)
			text.WriteString("    " + strings.ReplaceAll(wrapped, "\n", "\n    ") + "\n")
		}
	}
	return text.String()
}

// Form exposes the same maintained Charm form engine used by native Goravel
// prompts, adding per-session streams, cancellation, themes and width handling.
func (u *UI) Form(ctx context.Context, groups ...*huh.Group) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if u.policy.Mode != Rich {
		return errors.New("cursor-driven forms require rich terminal mode")
	}
	form := huh.NewForm(groups...).WithInput(u.input).WithOutput(u.output).
		WithAccessible(false).
		WithTheme(Theme(u.policy.Color)).WithShowHelp(true).WithShowErrors(true)
	if output, ok := u.output.(*os.File); ok {
		if width, height, err := term.GetSize(int(output.Fd())); err == nil {
			if width > 12 {
				form.WithWidth(min(88, width-2))
			}
			// Keep a large searchable catalogue inside a scrolling viewport;
			// otherwise terminal clipping hides the title and active question.
			if height > 8 {
				form.WithHeight(min(24, height-4))
			}
		}
	}
	err := form.RunWithContext(ctx)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, huh.ErrUserAborted) {
		return ErrCancelled
	}
	return err
}

func (u *UI) Input(ctx context.Context, label, suggestion string, validate func(string) error) (string, error) {
	if u.policy.Mode == Rich {
		answer := suggestion
		field := huh.NewInput().Title(SafeText(label)).Value(&answer)
		if u.hint != "" {
			field.Description(safeLines(u.hint))
		}
		if validate != nil {
			field.Validate(validate)
		}
		err := u.Form(ctx, huh.NewGroup(field))
		return answer, err
	}
	if err := u.explain(); err != nil {
		return "", err
	}
	for {
		answer, err := u.ask(ctx, label, suggestion)
		if err != nil {
			return "", err
		}
		if validate != nil {
			if err := validate(answer); err != nil {
				if err := u.Line(err.Error()); err != nil {
					return "", err
				}
				continue
			}
		}
		return answer, nil
	}
}

func (u *UI) Secret(ctx context.Context, label string, validate func(string) error) (string, error) {
	if u.policy.Mode != Rich {
		return "", errors.New("secret entry requires an interactive terminal; do not send credentials through a transcript")
	}
	answer := ""
	field := huh.NewInput().Title(SafeText(label)).EchoMode(huh.EchoModePassword).Value(&answer)
	if validate != nil {
		field.Validate(validate)
	}
	err := u.Form(ctx, huh.NewGroup(field))
	return answer, err
}

func validateOptions(options []Option) error {
	if len(options) == 0 {
		return errors.New("selection has no available options")
	}
	seen := map[string]bool{}
	for _, option := range options {
		if option.Value == "" || seen[option.Value] {
			return errors.New("selection values must be nonempty and unique")
		}
		seen[option.Value] = true
	}
	return nil
}

func (u *UI) Select(ctx context.Context, label string, options []Option, suggestion string) (string, error) {
	if err := validateOptions(options); err != nil {
		return "", err
	}
	if suggestion == "" {
		suggestion = options[0].Value
	}
	if _, ok := selection(options, suggestion); !ok {
		return "", fmt.Errorf("unknown default selection %q", suggestion)
	}
	if u.policy.Mode == Rich {
		choices := richOptions(options)
		answer := suggestion
		field := huh.NewSelect[string]().Title(SafeText(label)).Options(choices...).Value(&answer)
		if u.hint != "" {
			field.Description(safeLines(u.hint))
		}
		err := u.Form(ctx, huh.NewGroup(field))
		return answer, err
	}
	if err := u.explain(); err != nil {
		return "", err
	}
	if err := u.choices(options, nil); err != nil {
		return "", err
	}
	for {
		value, err := u.ask(ctx, label, suggestion)
		if err != nil {
			return "", err
		}
		if answer, ok := selection(options, value); ok {
			return answer, nil
		}
		if err := u.Line("Please type one of the numbers shown (or its name in brackets), or :cancel to stop."); err != nil {
			return "", err
		}
	}
}

// richOptions shows each explanation beside its choice. (A cursor-following
// DescriptionFunc would be read on a background goroutine: a data race.)
func richOptions(options []Option) []huh.Option[string] {
	choices := make([]huh.Option[string], 0, len(options))
	for _, option := range options {
		text := SafeText(option.Label)
		if option.Help != "" {
			text += " — " + SafeText(option.Help)
		}
		choices = append(choices, huh.NewOption(text, option.Value))
	}
	return choices
}

func selection(options []Option, value string) (string, bool) {
	for _, option := range options {
		if value == option.Value {
			return option.Value, true
		}
	}
	if number, err := strconv.Atoi(value); err == nil && number >= 1 && number <= len(options) {
		return options[number-1].Value, true
	}
	return "", false
}

func (u *UI) MultiSelect(ctx context.Context, label string, options []Option, suggestions []string) ([]string, error) {
	if err := validateOptions(options); err != nil {
		return nil, err
	}
	for _, value := range suggestions {
		if _, ok := selection(options, value); !ok {
			return nil, fmt.Errorf("unknown default checkbox %q", value)
		}
	}
	for _, option := range options {
		if option.Value == "none" || option.Value == "all" {
			return nil, errors.New("none and all are reserved checkbox commands")
		}
	}
	if u.policy.Mode == Rich {
		choices := richOptions(options)
		answer := append([]string{}, suggestions...)
		description := ""
		if u.hint != "" {
			description = safeLines(u.hint)
		}
		err := u.Form(ctx, huh.NewGroup(huh.NewMultiSelect[string]().Title(SafeText(label)).
			Description(description).Filterable(true).Options(choices...).Value(&answer)))
		return answer, err
	}
	if err := u.explain(); err != nil {
		return nil, err
	}
	selected := map[string]bool{}
	for _, value := range suggestions {
		selected[value] = true
	}
	if err := u.choices(options, selected); err != nil {
		return nil, err
	}
	if err := u.Line("Type the numbers or names to tick, separated by commas (for example 1,3). Type all for everything, or none for nothing."); err != nil {
		return nil, err
	}
	defaults := strings.Join(suggestions, ",")
	if defaults == "" {
		defaults = "none"
	}
	for {
		value, err := u.ask(ctx, label, defaults)
		if err != nil {
			return nil, err
		}
		if value == "none" {
			return []string{}, nil
		}
		selected := map[string]bool{}
		valid := true
		if value == "all" {
			for _, option := range options {
				selected[option.Value] = true
			}
		} else {
			for _, piece := range strings.Split(value, ",") {
				key, ok := selection(options, strings.TrimSpace(piece))
				if !ok {
					valid = false
					break
				}
				selected[key] = true
			}
		}
		if !valid {
			if err := u.Line("That is not one of the listed choices. Use their numbers or names, all, none, or :cancel to stop."); err != nil {
				return nil, err
			}
			continue
		}
		answer := []string{}
		for _, option := range options {
			if selected[option.Value] {
				answer = append(answer, option.Value)
			}
		}
		return answer, nil
	}
}

func (u *UI) Confirm(ctx context.Context, label string, suggestion bool) (bool, error) {
	if u.policy.Mode == Rich {
		answer := suggestion
		field := huh.NewConfirm().Title(SafeText(label)).Affirmative("Yes").Negative("No").Value(&answer)
		if u.hint != "" {
			field.Description(safeLines(u.hint))
		}
		err := u.Form(ctx, huh.NewGroup(field))
		return answer, err
	}
	if err := u.explain(); err != nil {
		return false, err
	}
	defaultText := "n"
	if suggestion {
		defaultText = "y"
	}
	for {
		value, err := u.ask(ctx, label+" (y/n)", defaultText)
		if err != nil {
			return false, err
		}
		switch strings.ToLower(value) {
		case "y", "yes":
			return true, nil
		case "n", "no":
			return false, nil
		}
		if err := u.Line("Please type y for yes or n for no (or :cancel to stop)."); err != nil {
			return false, err
		}
	}
}

func (u *UI) choices(options []Option, selected map[string]bool) error {
	for index, option := range options {
		prefix := ""
		if selected != nil {
			prefix = "[ ] "
			if selected[option.Value] {
				prefix = "[x] "
			}
		}
		if _, err := fmt.Fprintln(u.output, wrapText(fmt.Sprintf("%s%d. %s (%s)", prefix, index+1, SafeText(option.Label), SafeText(option.Value)), u.outputWidth(), "  ")); err != nil {
			return err
		}
		if option.Help != "" {
			indent := strings.Repeat(" ", len(prefix)+5)
			if _, err := fmt.Fprintln(u.output, wrapText(SafeText(option.Help), u.outputWidth(), indent)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (u *UI) ask(ctx context.Context, label, suggestion string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	prompt := SafeText(label)
	if suggestion != "" {
		prompt += " [" + SafeText(suggestion) + "]"
	}
	if _, err := fmt.Fprint(u.output, prompt+": "); err != nil {
		return "", fmt.Errorf("write prompt: %w", err)
	}
	type line struct {
		value string
		err   error
	}
	read := func() line { value, err := u.reader.ReadString('\n'); return line{value, err} }
	var answer line
	if ctx.Done() == nil {
		answer = read()
	} else {
		result := make(chan line, 1)
		go func() { result <- read() }()
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case answer = <-result:
		}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if strings.ContainsRune(answer.value, '\x03') {
		return "", ErrCancelled
	}
	if answer.err != nil {
		return "", fmt.Errorf("input ended before confirmation: %w", answer.err)
	}
	value := strings.TrimSpace(answer.value)
	if value == ":cancel" {
		return "", ErrCancelled
	}
	if value == "" {
		return suggestion, nil
	}
	return value, nil
}
