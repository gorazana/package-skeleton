package terminal

import "testing"

func TestPolicySelectsRichOnlyForInteractiveTerminals(t *testing.T) {
	cases := []struct {
		name    string
		request string
		env     Environment
		want    Mode
		color   bool
	}{
		{"terminal", "auto", Environment{InputTTY: true, OutputTTY: true, Term: "xterm-256color"}, Rich, true},
		{"pipe", "auto", Environment{OutputTTY: true, Term: "xterm"}, Plain, false},
		{"redirect", "auto", Environment{InputTTY: true, Term: "xterm"}, Plain, false},
		{"ci", "auto", Environment{InputTTY: true, OutputTTY: true, Term: "xterm", CI: true}, Plain, false},
		{"dumb", "auto", Environment{InputTTY: true, OutputTTY: true, Term: "dumb"}, Plain, false},
		{"no-color-preserves-keyboard-ui", "auto", Environment{InputTTY: true, OutputTTY: true, Term: "xterm", NoColor: true}, Rich, false},
		{"accessible", "auto", Environment{InputTTY: true, OutputTTY: true, Term: "xterm", Accessible: true}, Plain, false},
		{"plain-request", "plain", Environment{InputTTY: true, OutputTTY: true, Term: "xterm"}, Plain, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Resolve(tc.request, tc.env)
			if err != nil || got.Mode != tc.want || got.Color != tc.color {
				t.Fatalf("got %+v, %v; want %s/color=%v", got, err, tc.want, tc.color)
			}
		})
	}
}

func TestInvalidOrForcedUnsupportedTerminalIsRejected(t *testing.T) {
	for _, request := range []string{"unknown", "rich"} {
		if _, err := Resolve(request, Environment{}); err == nil {
			t.Fatalf("accepted %q without a terminal", request)
		}
	}
	if _, err := Resolve("rich", Environment{InputTTY: true, OutputTTY: true, Term: "xterm", CI: true}); err == nil {
		t.Fatal("forced rich accepted in CI")
	}
}
