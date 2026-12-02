package utils

import (
	"slices"
	"testing"
)

// counts used by the TopX/BottomX tests: keys 1 and 2 tie on count 3.
var sampleCounts = map[string]int{"1": 3, "2": 3, "3": 1, "4": 2}

func TestTopX(t *testing.T) {
	tests := []struct {
		name string
		x    int
		want []KeyValue
	}{
		{"top two, tie broken by larger key", 2, []KeyValue{{2, 3}, {1, 3}}},
		{"x larger than len returns all", 10, []KeyValue{{2, 3}, {1, 3}, {4, 2}, {3, 1}}},
		{"x of 0 returns all", 0, []KeyValue{{2, 3}, {1, 3}, {4, 2}, {3, 1}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := TopX(sampleCounts, tt.x)
			if !slices.Equal(got, tt.want) {
				t.Errorf("TopX(%d) = %v, want %v", tt.x, got, tt.want)
			}
		})
	}
}

func TestBottomX(t *testing.T) {
	tests := []struct {
		name string
		x    int
		want []KeyValue
	}{
		{"bottom two", 2, []KeyValue{{3, 1}, {4, 2}}},
		{"tie broken by larger key", 4, []KeyValue{{3, 1}, {4, 2}, {2, 3}, {1, 3}}},
		{"x larger than len returns all", 10, []KeyValue{{3, 1}, {4, 2}, {2, 3}, {1, 3}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BottomX(sampleCounts, tt.x)
			if !slices.Equal(got, tt.want) {
				t.Errorf("BottomX(%d) = %v, want %v", tt.x, got, tt.want)
			}
		})
	}
}

func TestTopXEmpty(t *testing.T) {
	if got := TopX(map[string]int{}, 3); len(got) != 0 {
		t.Errorf("TopX(empty) = %v, want empty", got)
	}
}

func TestMakeSlicePanicsOnNonNumber(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic for non-numeric key")
		}
	}()
	makeSlice(map[string]int{"abc": 1})
}
