package day04

import (
	"os"
	"testing"
)

func TestExample(t *testing.T) {
	tests := []struct {
		name  string
		solve func(string) int
		input string
		want  int
	}{
		{"part 1", Solution, "testdata/examplePart1.txt", 16},
		{"part 2", SolutionP2, "testdata/examplePart2.txt", 16},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := os.Stat(tt.input); err != nil {
				t.Skip("add the example input to day02/" + tt.input)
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
