package types

import (
	"reflect"
	"testing"
)

func TestTagsUseTheSameCaseFoldingForIdentityAndSearch(t *testing.T) {
	names := []string{"Build", "BUILD", "Σ", "ς", "σ", "K", "K", "文"}
	want := []string{"Build", "Σ", "K", "文"}
	if got := UniqueTags(names); !reflect.DeepEqual(got, want) {
		t.Fatalf("unique tags = %v, want %v", got, want)
	}
	queries := NewTagSearch([]string{" ς ", "Σ"})
	if len(queries) != 1 || !queries.Matches([]string{"suite-σ"}) {
		t.Fatalf("inconsistent substring matching for %v", queries)
	}
}
