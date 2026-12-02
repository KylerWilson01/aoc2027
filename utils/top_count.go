package utils

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
)

type KeyValue struct {
	Key   int
	Count int
}

func TopX(counts map[string]int, x int) []KeyValue {
	items := makeSlice(counts)

	slices.SortFunc(items, func(a, b KeyValue) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(b.Key, a.Key))
	})

	if x > 0 {
		return items[:min(x, len(items))]
	}

	return items
}

func BottomX(counts map[string]int, x int) []KeyValue {
	items := makeSlice(counts)

	slices.SortFunc(items, func(a, b KeyValue) int {
		return cmp.Or(cmp.Compare(a.Count, b.Count), cmp.Compare(b.Key, a.Key))
	})

	if x > 0 {
		return items[:min(x, len(items))]
	}

	return items
}

func makeSlice(counts map[string]int) []KeyValue {
	items := make([]KeyValue, 0, len(counts))
	for k, v := range counts {
		id, err := strconv.Atoi(k)
		if err != nil {
			panic(fmt.Sprintf("bad number %q: %v", k, err))
		}

		items = append(items, KeyValue{Key: id, Count: v})
	}
	return items
}
