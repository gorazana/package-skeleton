package models

import "testing"

func TestTableMatchesThePackageMigration(t *testing.T) {
	if got := (&SkeletonRecord{}).TableName(); got != "skeleton_records" {
		t.Fatalf("table %q", got)
	}
}
