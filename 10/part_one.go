package main

import (
	"fmt"
	"os"
	"strings"
)

type Point struct {
	x int
	y int
}

var dirs = []Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}

func readRegions() [][]string {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	var rs [][]string
	for r := range strings.SplitSeq(strings.TrimSpace(string(f)), "\n\n") {
		rs = append(rs, strings.Split(r, "\n"))
	}
	return rs
}

// search returns the fewest moves from p to the nearest shelter.
func search(mp []string, p Point) int {
	seen := map[Point]bool{p: true}
	q := []Point{p}
	for d := 0; len(q) > 0; d++ {
		var nq []Point
		for _, c := range q {
			if mp[c.y][c.x] == 'S' {
				return d
			}
			for _, dl := range dirs {
				n := Point{c.x + dl.x, c.y + dl.y}
				if mp[n.y][n.x] != '#' && !seen[n] {
					seen[n] = true
					nq = append(nq, n)
				}
			}
		}
		q = nq
	}
	panic("no shelter")
}

func partOne() {
	ans := 1
	for _, mp := range readRegions() {
		s := 0
		for y, l := range mp {
			for x := range len(l) {
				if l[x] == '@' {
					s += search(mp, Point{x, y})
				}
			}
		}
		ans *= s
	}
	fmt.Println(ans)
}
