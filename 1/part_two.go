package main

import (
	"fmt"
	"slices"
)

func partTwo() {
	m := countIds()
	ids := make([]int, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b int) int { return m[a] - m[b] })

	answer := 1
	for _, id := range ids[:3] {
		answer *= id
	}
	fmt.Println(answer)
}
