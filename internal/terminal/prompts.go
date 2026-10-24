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
	"text/tabwriter"
	"unicode"

	"github.com/charmbracelet/huh"
	"golang.org/x/term"
)

var ErrCancelled = errors.New("interaction cancelled")

type Option struct{ Label, Value string }
type Row struct{ Label, Value string }

// UI is one exclusive interaction session. It owns its input buffer and theme;
// it never changes Goravel's global theme, process streams or colour profile.
// Callers collect and validate answers before performing any filesystem writes.
type UI struct {
	input  io.Reader
	output io.Writer
	reader *bufio.Reader
	policy Policy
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
		if _, err := fmt.Fprintln(u.output, Theme(u.policy.Color).Group.Title.Render(SafeText(title))); err != nil {
			return err
		}
	} else if err := u.Line(title); err != nil {
		return err
	}
	w := tabwriter.NewWriter(u.output, 0, 4, 2, ' ', 0)
	for _, row := range rows {
		if _, err := fmt.Fprintf(w, "  %s\t%s\n", SafeText(row.Label), SafeText(row.Value)); err != nil {
			return err
		}
	}
	return w.Flush()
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
		if validate != nil {
			field.Validate(validate)
		}
		err := u.Form(ctx, huh.NewGroup(field))
		return answer, err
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
		choices := make([]huh.Option[string], 0, len(options))
		for _, option := range options {
			choices = append(choices, huh.NewOption(SafeText(option.Label), option.Value))
		}
		answer := suggestion
		err := u.Form(ctx, huh.NewGroup(huh.NewSelect[string]().Title(SafeText(label)).Options(choices...).Value(&answer)))
		return answer, err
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
		if err := u.Line("Choose an option number or its value, or type :cancel."); err != nil {
			return "", err
		}
	}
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
		choices := make([]huh.Option[string], 0, len(options))
		for _, option := range options {
			choices = append(choices, huh.NewOption(SafeText(option.Label), option.Value))
		}
		answer := append([]string{}, suggestions...)
		err := u.Form(ctx, huh.NewGroup(huh.NewMultiSelect[string]().Title(SafeText(label)).
			Description("Space toggles a checkbox · / filters · Enter continues").Filterable(true).Options(choices...).Value(&answer)))
		return answer, err
	}
	selected := map[string]bool{}
	for _, value := range suggestions {
		selected[value] = true
	}
	if err := u.choices(options, selected); err != nil {
		return nil, err
	}
	if err := u.Line("Choose comma-separated option numbers/values; all selects all; none clears the selection."); err != nil {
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
			if err := u.Line("Choose only listed option numbers/values, all, none or :cancel."); err != nil {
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
		err := u.Form(ctx, huh.NewGroup(huh.NewConfirm().Title(SafeText(label)).Affirmative("Yes").Negative("No").Value(&answer)))
		return answer, err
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
		if err := u.Line("Please answer yes or no, or type :cancel."); err != nil {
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
		if _, err := fmt.Fprintf(u.output, "  %s%d. %s (%s)\n", prefix, index+1, SafeText(option.Label), SafeText(option.Value)); err != nil {
			return err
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
