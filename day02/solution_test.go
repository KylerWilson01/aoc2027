package day02

import (
	"os"
	"testing"
)

func TestTravel(t *testing.T) {
	tests := []struct {
		route string
		want  int
	}{
		{"", 0},
		{"o", 1},      // r -> o is one step
		{"v", 5},      // r -> v goes the long way round
		{"r", 6},      // staying on r is a full lap
		{"or", 6},     // r -> o (1) then o -> r (5)
		{"oo", 7},     // repeat costs a full lap
		{"oygbvr", 6}, // one clean lap in order
	}

	for _, tt := range tests {
		t.Run(tt.route, func(t *testing.T) {
			if got := travel(tt.route); got != tt.want {
				t.Errorf("travel(%q) = %d, want %d", tt.route, got, tt.want)
			}
		})
	}
}

func TestTravelPanicsOnBadWaypoint(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic for unknown waypoint")
		}
	}()
	travel("rx")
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
		{"part 1", Solution, "testdata/examplePart1.txt", 30},
		{"part 2", SolutionP2, "testdata/examplePart2.txt", 103},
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
