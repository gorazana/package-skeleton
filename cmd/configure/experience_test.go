package main

import (
	"context"
	"errors"
	"testing"

	"github.com/gorazana/package-skeleton/internal/scaffold"
	"github.com/gorazana/package-skeleton/internal/terminal"
)

type scriptedPresenter struct {
	actions    []string
	calls      int
	collectErr error
	displayErr error
	cancel     func()
}

func (s *scriptedPresenter) Collect(context.Context, *answers) error { return s.collectErr }
func (s *scriptedPresenter) Review(_ context.Context, _ scaffold.Result) (string, error) {
	if s.cancel != nil {
		s.cancel()
	}
	if s.displayErr != nil {
		return "", s.displayErr
	}
	if s.calls >= len(s.actions) {
		return "cancel", nil
	}
	action := s.actions[s.calls]
	s.calls++
	return action, nil
}
func (*scriptedPresenter) Invalid(context.Context, error) error { return errors.New("invalid input") }
func (s *scriptedPresenter) Done(scaffold.Result) error         { return s.displayErr }

func TestExperienceNeverMutatesWithoutValidatedConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		actions                  []string
		dry                      bool
		wantWrites, wantPreviews int
		wantCancel               bool
	}{
		{"cancel", []string{"cancel"}, false, 0, 1, true},
		{"apply", []string{"apply"}, false, 1, 1, false},
		{"edit", []string{"edit", "apply"}, false, 1, 2, false},
		{"dry-run", []string{"apply"}, true, 0, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writes, previews := 0, 0
			generate := func(_ string, o scaffold.Options) (scaffold.Result, error) {
				if o.DryRun {
					previews++
				} else {
					writes++
				}
				return scaffold.Result{Module: o.Module, DryRun: o.DryRun}, nil
			}
			ui := &scriptedPresenter{actions: tc.actions}
			err := configureExperience(context.Background(), "source", answers{options: scaffold.Options{Module: "example.com/a/b", DryRun: tc.dry}}, ui, generate)
			if errors.Is(err, terminal.ErrCancelled) != tc.wantCancel || (!tc.wantCancel && err != nil) {
				t.Fatalf("error %v", err)
			}
			if writes != tc.wantWrites || previews != tc.wantPreviews {
				t.Fatalf("writes=%d previews=%d", writes, previews)
			}
		})
	}
}
func TestExperienceCancellationAndOutputFailuresAbortBeforeMutation(t *testing.T) {
	for _, kind := range []string{"collect", "review", "context"} {
		t.Run(kind, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			ui := &scriptedPresenter{actions: []string{"apply"}}
			switch kind {
			case "collect":
				ui.collectErr = terminal.ErrCancelled
			case "review":
				ui.displayErr = errors.New("broken output")
			case "context":
				ui.cancel = cancel
			}
			writes := 0
			err := configureExperience(ctx, "source", answers{}, ui, func(_ string, o scaffold.Options) (scaffold.Result, error) {
				if !o.DryRun {
					writes++
				}
				return scaffold.Result{}, nil
			})
			if err == nil || writes != 0 {
				t.Fatalf("error=%v writes=%d", err, writes)
			}
		})
	}
}
