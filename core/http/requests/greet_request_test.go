package requests

import (
	"errors"
	"testing"
)

type data struct {
	values map[string]any
	err    error
}

func (d *data) Get(key string) (any, bool) { value, ok := d.values[key]; return value, ok }
func (d *data) Set(key string, value any) error {
	if d.err != nil {
		return d.err
	}
	d.values[key] = value
	return nil
}
func (d *data) All() map[string]any { return d.values }

func TestGreetRequestRulesAndAuthorization(t *testing.T) {
	request := NewGreetRequest(7)
	if err := request.Authorize(nil); err != nil {
		t.Fatalf("authorization belongs to host middleware: %v", err)
	}
	rules := request.Rules(nil)
	if len(rules) != 1 || rules["name"] != "string|max:7" {
		t.Fatalf("rules %v", rules)
	}
}

func TestPrepareForValidationTrimsOnlyStrings(t *testing.T) {
	request := NewGreetRequest(7)
	cases := []struct {
		name  string
		input map[string]any
		want  any
	}{
		{"trimmed", map[string]any{"name": "  Ada \t"}, "Ada"},
		{"array preserved for rejection", map[string]any{"name": []string{" a ", "b"}}, []string{" a ", "b"}},
		{"number preserved", map[string]any{"name": 12}, 12},
	}
	for _, tc := range cases {
		values := &data{values: tc.input}
		if err := request.PrepareForValidation(nil, values); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		got := values.values["name"]
		if slice, ok := tc.want.([]string); ok {
			if gotSlice, ok := got.([]string); !ok || len(gotSlice) != 2 || gotSlice[0] != slice[0] {
				t.Fatalf("%s: %#v", tc.name, got)
			}
			continue
		}
		if got != tc.want {
			t.Fatalf("%s: got %#v", tc.name, got)
		}
	}
	absent := &data{values: map[string]any{}}
	if err := request.PrepareForValidation(nil, absent); err != nil || len(absent.values) != 0 {
		t.Fatalf("absent name was invented: %v %v", absent.values, err)
	}
	failure := errors.New("read-only")
	if err := request.PrepareForValidation(nil, &data{values: map[string]any{"name": " x "}, err: failure}); !errors.Is(err, failure) {
		t.Fatalf("set failure hidden: %v", err)
	}
}
