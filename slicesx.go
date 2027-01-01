// Package slicesx provides small helpers for working with slices and maps.
package slicesx

import (
	"cmp"
	"slices"
	"strings"
)

// Map returns what of gives for each item.
func Map[T, R any](list []T, of func(T) R) []R {
	var out []R
	for _, item := range list {
		out = append(out, of(item))
	}
	return out
}

// Filter returns the items that keep accepts, in their order.
func Filter[T any](list []T, keep func(T) bool) []T {
	var out []T
	for _, item := range list {
		if keep(item) {
			out = append(out, item)
		}
	}
	return out
}

// Count returns how many items matches accepts.
func Count[T any](list []T, matches func(T) bool) int {
	total := 0
	for _, item := range list {
		if matches(item) {
			total++
		}
	}
	return total
}

// Find returns the first item that matches accepts; false when there is none.
func Find[T any](list []T, matches func(T) bool) (T, bool) {
	if i := slices.IndexFunc(list, matches); i >= 0 {
		return list[i], true
	}
	var none T
	return none, false
}

// AppendUnique appends items that are not already present in the slice, in their order
// (slices.Compact only drops repeated neighbours).
func AppendUnique[T comparable](list []T, items ...T) []T {
	for _, item := range items {
		if !slices.Contains(list, item) {
			list = append(list, item)
		}
	}
	return list
}

// SortUnique sorts the slice in place and removes duplicate elements.
func SortUnique[T cmp.Ordered](values []T) []T {
	slices.Sort(values)
	return slices.Compact(values)
}

// SortBy returns a new slice sorted by the value that of gives.
func SortBy[T any, K cmp.Ordered](list []T, of func(T) K) []T {
	out := slices.Clone(list)
	slices.SortFunc(out, func(a, b T) int {
		return cmp.Compare(of(a), of(b))
	})
	return out
}

// CleanTexts trims the texts and drops the empty and the repeated ones, in their order.
func CleanTexts(texts []string) []string {
	var out []string
	seen := make(map[string]bool, len(texts))
	for _, text := range texts {
		if text = strings.TrimSpace(text); text != "" && !seen[text] {
			seen[text] = true
			out = append(out, text)
		}
	}
	return out
}

// CleanTextMap trims values in place, drops empty entries and returns nil when none remain.
func CleanTextMap[K comparable](values map[K]string) map[K]string {
	for key, value := range values {
		if value = strings.TrimSpace(value); value == "" {
			delete(values, key)
		} else {
			values[key] = value
		}
	}
	if len(values) == 0 {
		return nil
	}
	return values
}

// Unique returns the items without repeats, in their order.
func Unique[T comparable](list []T) []T {
	var out []T
	seen := make(map[T]bool, len(list))
	for _, item := range list {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}

// GroupBy groups the items by the key that of gives, keeping their order.
func GroupBy[T any, K comparable](list []T, of func(T) K) map[K][]T {
	out := make(map[K][]T)
	for _, item := range list {
		key := of(item)
		out[key] = append(out[key], item)
	}
	return out
}

// KeyBy indexes the items by the key that of gives; the last one wins.
func KeyBy[T any, K comparable](list []T, of func(T) K) map[K]T {
	out := make(map[K]T, len(list))
	for _, item := range list {
		out[of(item)] = item
	}
	return out
}
