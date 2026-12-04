package day03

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
		{"part 1", Solution, "testdata/examplePart1_1.txt", 1},
		{"part 1", Solution, "testdata/examplePart1_2.txt", 1},
		{"part 1", Solution, "testdata/examplePart1_3.txt", 1},
		{"part 1", Solution, "testdata/examplePart1_4.txt", 1},
		{"part 1", Solution, "testdata/examplePart1_5.txt", 2},
		{"part 1", Solution, "testdata/examplePart1_6.txt", 2},
		{"part 1", Solution, "testdata/examplePart1_7.txt", 2},
		{"part 1", Solution, "testdata/examplePart1_8.txt", 2},
		{"part 1", Solution, "testdata/examplePart1_9.txt", 5},
		{"part 1", Solution, "testdata/examplePart1_10.txt", 30},
		{"part 2 1", SolutionP2, "testdata/examplePart2_1.txt", 1},
		{"part 2 2", SolutionP2, "testdata/examplePart2_2.txt", 1},
		{"part 2 3", SolutionP2, "testdata/examplePart2_3.txt", 1},
		{"part 2 4", SolutionP2, "testdata/examplePart2_4.txt", 1},
		{"part 2 5", SolutionP2, "testdata/examplePart2_5.txt", 6},
		{"part 2 6", SolutionP2, "testdata/examplePart2_6.txt", 6},
		{"part 2 7", SolutionP2, "testdata/examplePart2_7.txt", 5},
		{"part 2 8", SolutionP2, "testdata/examplePart2_8.txt", 196},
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
