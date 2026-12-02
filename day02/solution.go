package day02

import (
	"cmp"
	"slices"

	"github.com/KylerWilson01/aoc-2026/utils"
)

// roygbv repeats so we can just have a list and loop through it for the next waypoint
var waypoints = map[rune]int{'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

func Solution(p string) int {
	lines := utils.Parse(p)
	input := lines[0]
	if input == "" {
		panic("an input needs to be provided")
	}

	return travel(input)
}

func SolutionP2(p string) int {
	lines := utils.Parse(p)
	input := lines[0]
	if input == "" {
		panic("an input needs to be provided")
	}

	inputSlice := []rune(input)

	slices.SortFunc(inputSlice, func(a, b rune) int {
		return cmp.Compare(waypoints[b], waypoints[a])
	})

	input = string(inputSlice)

	return travel(input)
}

func travel(input string) int {
	dist, curr := 0, waypoints['r']

	for _, w := range input {
		count, ok := waypoints[w]

		if !ok {
			panic("not a waypoint")
		}

		d := (count - curr + len(waypoints)) % len(waypoints)
		if d == 0 {
			d = len(waypoints)
		}

		dist += d
		curr = count
	}

	return dist
}
