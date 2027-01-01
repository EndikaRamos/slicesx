package slicesx

import (
	"slices"
	"testing"
)

func TestSortBy(t *testing.T) {
	type user struct {
		name string
		age  int
	}
	users := []user{{"Zoe", 20}, {"Ana", 30}, {"Luis", 10}}
	original := slices.Clone(users)

	byName := SortBy(users, func(u user) string { return u.name })
	if !slices.Equal(byName, []user{{"Ana", 30}, {"Luis", 10}, {"Zoe", 20}}) {
		t.Fatalf("unexpected name order: %v", byName)
	}

	byAge := SortBy(users, func(u user) int { return u.age })
	if !slices.Equal(byAge, []user{{"Luis", 10}, {"Zoe", 20}, {"Ana", 30}}) {
		t.Fatalf("unexpected age order: %v", byAge)
	}

	if !slices.Equal(users, original) {
		t.Fatalf("original slice was modified: %v", users)
	}

	byAge[0] = user{}
	if !slices.Equal(users, original) {
		t.Fatal("sorted slice shares storage with original")
	}
}

func TestSortByEmpty(t *testing.T) {
	of := func(s string) string { return s }
	if SortBy([]string(nil), of) != nil {
		t.Fatal("nil slice should remain nil")
	}
	empty := SortBy([]string{}, of)
	if empty == nil || len(empty) != 0 {
		t.Fatal("empty slice should remain non-nil and empty")
	}
}
