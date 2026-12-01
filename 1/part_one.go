package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func must[T any](a T, err error) T {
	if err != nil {
		panic(err)
	}
	return a
}

func countIds() map[int]int {
	f := must(os.ReadFile("input.txt"))
	m := make(map[int]int)
	for l := range strings.SplitSeq(strings.TrimSpace(string(f)), "\n") {
		m[must(strconv.Atoi(l))]++
	}
	return m
}

func partOne() {
	m := countIds()
	ids := make([]int, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b int) int { return m[b] - m[a] })

	answer := 1
	for _, id := range ids[:3] {
		answer *= id
	}
	fmt.Println(answer)
}
