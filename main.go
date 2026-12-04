package main

import (
	"fmt"

	"github.com/KylerWilson01/aoc-2026/day01"
	"github.com/KylerWilson01/aoc-2026/day02"
	"github.com/KylerWilson01/aoc-2026/day03"
	"github.com/KylerWilson01/aoc-2026/day04"
)

func main() {
	fmt.Println("Day 1:")
	fmt.Println(day01.Solution("day01/test.txt"))
	fmt.Println(day01.SolutionP2("day01/test.txt"))

	fmt.Println("\nDay 2:")
	fmt.Println(day02.Solution("day02/test.txt"))
	fmt.Println(day02.SolutionP2("day02/test.txt"))

	fmt.Println("\nDay 3:")
	fmt.Println(day03.Solution("day03/test.txt"))
	fmt.Println(day03.SolutionP2("day03/test.txt"))

	fmt.Println("\nDay 4:")
	fmt.Println(day04.Solution("day04/test.txt"))
	fmt.Println(day04.SolutionP2("day04/test.txt"))
}
