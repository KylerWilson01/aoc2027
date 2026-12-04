package day03

import (
	"slices"
	"strings"

	"github.com/KylerWilson01/aoc-2026/utils"
)

type Coord struct {
	X int
	Y int
}

var posNeg = []int{1, -1}

const (
	TREE   = '#'
	GROUND = '.'
)

func Solution(p string) int {
	lines := utils.Parse(p)
	allTrees := findTrees(lines)

	count := 0
	for _, list := range allTrees {
		for i := 0; i < len(list); i++ {
			tree1 := list[i]

			for j := i + 1; j < len(list); j++ {
				tree2 := list[j]
				yDiff := tree1.Y - tree2.Y
				xDiff := tree1.X - tree2.X

				posDiff := []Coord{
					{X: tree1.X + yDiff, Y: tree1.Y + xDiff},
					{X: tree2.X + yDiff, Y: tree2.Y + xDiff},
				}

				exists := coordsExist(posDiff, allTrees)

				if exists {
					count++
				}
			}
		}
	}

	return count
}

func SolutionP2(p string) int {
	lines := utils.Parse(p)
	trees := []Coord{}
	set := map[Coord]bool{}

	for y, line := range lines {
		for x, r := range line {
			if r == TREE {
				c := Coord{x, y}
				trees = append(trees, c)
				set[c] = true
			}
		}
	}

	count := findNodes(trees, set)

	return count / 4
}

func findNodes(trees []Coord, set map[Coord]bool) int {
	count := 0

	for i, a := range trees {
		for _, b := range trees[i+1:] {
			dy, dx := b.Y-a.Y, b.X-a.X

			for _, s := range posNeg {
				ox, oy := -dy*s, dx*s
				if set[Coord{a.X + ox, a.Y + oy}] && set[Coord{b.X + ox, b.Y + oy}] {
					count++
				}
			}
		}
	}
	return count
}

func coordsExist(possibleCords []Coord, allTrees map[int][]Coord) bool {
	exists := true
	for _, coord := range possibleCords {
		row := allTrees[coord.Y]

		if !slices.Contains(row, coord) {
			exists = false
		}
	}
	return exists
}

func findTrees(lines []string) map[int][]Coord {
	allTrees := make(map[int][]Coord)

	for yCoord, line := range lines {
		for xCoord, r := range line {
			if r == TREE {
				allTrees[yCoord] = append(allTrees[yCoord], Coord{X: xCoord, Y: yCoord})
			}
		}
	}

	return allTrees
}
