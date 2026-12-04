package day04

import (
	"strings"

	"github.com/KylerWilson01/aoc-2026/utils"
)

const UNKNOWN = '?'

func Solution(p string) int {
	barcords := utils.Parse(p)

	count := 0

	for _, barcode := range barcords {
		patternLength := 1

		for !fitsPattern(barcode, patternLength) {
			patternLength++
		}

		count += patternLength
	}

	return count
}

func SolutionP2(p string) int {
	barcords := utils.Parse(p)

	count := 1

	for !fitsPattern(strings.Join(barcords, ""), count) {
		count++
	}

	return count
}

func fitsPattern(barcode string, patternLength int) bool {
	slots := make(map[int]rune)

	for position, color := range barcode {
		slotIdx := position % patternLength
		if color == UNKNOWN {
			continue
		}

		if c, ok := slots[slotIdx]; ok && c != color {
			return false
		}

		slots[slotIdx] = color
	}

	return true
}
