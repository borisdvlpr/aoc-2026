package main

import (
	"fmt"
	"os"
	"strings"
)

func must[T any](a T, err error) T {
	if err != nil {
		panic(err)
	}
	return a
}

func parse() map[string][]string {
	f := must(os.ReadFile("input.txt"))
	adj := map[string][]string{}
	for l := range strings.FieldsSeq(string(f)) {
		a, r, _ := strings.Cut(l, "-")
		for b := range strings.SplitSeq(r, ",") {
			adj[a] = append(adj[a], b)
			adj[b] = append(adj[b], a)
		}
	}
	return adj
}

// search from all four corners at once, the middle is reached last
func findMiddle(adj map[string][]string) string {
	var q []string
	seen := map[string]bool{}
	for k, v := range adj {
		if len(v) == 2 {
			q = append(q, k)
			seen[k] = true
		}
	}
	for i := 0; i < len(q); i++ {
		for _, v := range adj[q[i]] {
			if !seen[v] {
				seen[v] = true
				q = append(q, v)
			}
		}
	}
	return q[len(q)-1]
}

func partOne() {
	fmt.Println(findMiddle(parse()))
}
