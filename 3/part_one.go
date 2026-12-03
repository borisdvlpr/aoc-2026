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

func readMap() []string {
	f := must(os.ReadFile("input.txt"))
	return strings.Split(strings.TrimSpace(string(f)), "\n")
}

// countSquares treats each tree as a top-left corner and checks every square size.
func countSquares(mp []string) int {
	n := 0
	for y := range mp {
		for x := range mp[y] {
			if mp[y][x] != '#' {
				continue
			}
			for d := 1; y+d < len(mp) && x+d < len(mp[y]); d++ {
				if mp[y][x+d] == '#' && mp[y+d][x] == '#' && mp[y+d][x+d] == '#' {
					n++
				}
			}
		}
	}
	return n
}

func partOne() {
	fmt.Println(countSquares(readMap()))
}
