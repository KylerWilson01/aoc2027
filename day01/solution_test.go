package day01

import (
	"maps"
	"os"
	"testing"

	"github.com/KylerWilson01/aoc-2026/utils"
)

func TestMakeCounts(t *testing.T) {
	got := makeCounts([]string{"5", "5", "", "7"})
	want := map[string]int{"5": 2, "7": 1}
	if !maps.Equal(got, want) {
		t.Errorf("makeCounts = %v, want %v", got, want)
	}
}

func TestProduct(t *testing.T) {
	tests := []struct {
		name  string
		items []utils.KeyValue
		want  int
	}{
		{"three items", []utils.KeyValue{{Key: 2}, {Key: 3}, {Key: 4}}, 24},
		{"empty is 1", nil, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := product(tt.items); got != tt.want {
				t.Errorf("product = %d, want %d", got, tt.want)
			}
		})
	}
}

// Each part has its own example input in testdata/ and the answer
// the puzzle gives for it. A part is skipped until its file exists
// and its want is filled in.
func TestExample(t *testing.T) {
	tests := []struct {
		name  string
		solve func(string) int
		input string
		want  int
	}{
		{"part 1", Solution, "testdata/examplePart1.txt", 186276},
		{"part 2", SolutionP2, "testdata/examplePart2.txt", 193050},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := os.Stat(tt.input); err != nil {
				t.Skip("add the example input to day01/" + tt.input)
			}
			if tt.want == 0 {
				t.Skip("expected answer not filled in yet")
			}
			if got := tt.solve(tt.input); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
