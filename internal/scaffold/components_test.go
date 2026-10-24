package scaffold

import (
	"reflect"
	"testing"
)

func TestFamilyPresetsAreDependencyCompleteAndMinimal(t *testing.T) {
	for family, want := range map[PackageFamily][]string{
		FamilyFramework: {"commands", "database", "http"}, FamilyDomain: {"commands", "database", "http"},
		FamilyAPI: {"commands", "http"}, FamilyAdmin: {"commands", "database", "http"}, FamilyAdapter: {}, FamilyTool: {"commands"}, FamilyLibrary: {},
	} {
		got, err := ResolveComponents(family, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v want %v", family, got, want)
		}
	}
	got, err := ResolveComponents(FamilyFramework, []string{"http", "http", "commands"}, true)
	if err != nil || !reflect.DeepEqual(got, []string{"commands", "http"}) {
		t.Fatalf("explicit selection: %v %v", got, err)
	}
	if _, err := ResolveComponents(FamilyFramework, []string{"invented"}, true); err == nil {
		t.Fatal("unknown component accepted")
	}
	if _, err := ResolveComponents(FamilyLibrary, []string{"database"}, true); err == nil {
		t.Fatal("plain library accepted framework database")
	}
}
