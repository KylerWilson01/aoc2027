package day01

import (
	"github.com/KylerWilson01/aoc-2026/utils"
)

func Solution(p string) int {
	lines := utils.Parse(p)
	counts := makeCounts(lines)

	tops := utils.TopX(counts, 3)
	return product(tops)
}

func SolutionP2(p string) int {
	lines := utils.Parse(p)
	counts := makeCounts(lines)

	bottoms := utils.BottomX(counts, 3)
	return product(bottoms)
}

func product(items []utils.KeyValue) int {
	result := 1

	for _, v := range items {
		result = result * v.Key
	}

	return result
}

func makeCounts(lines []string) map[string]int {
	counts := make(map[string]int)

	for _, v := range lines {
		if v == "" {
			continue
		}

		counts[v]++
	}
	return counts
}
