package main

import (
	"fmt"
	"math/bits"
	"os"
	"strings"
)

// Direction bits: up, down, left, right.
const (
	U = 1
	D = 2
	L = 4
	R = 8
)

var (
	shapes = "|-F7LJ"
	conns  = []int{U | D, L | R, D | R, D | L, U | R, U | L}
	costs  = []int{2, 3, 5, 7, 11, 13}
	deltas = map[int][2]int{U: {0, -1}, D: {0, 1}, L: {-1, 0}, R: {1, 0}}
	opp    = map[int]int{U: D, D: U, L: R, R: L}
)

func readBoard() []string {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	return strings.Split(strings.TrimSpace(string(f)), "\n")
}

// initDomains returns, per cell, a bitmask of the shapes it may still be (0 for obstructions).
func initDomains(mp []string) [][]int {
	dm := make([][]int, len(mp))
	for y, l := range mp {
		dm[y] = make([]int, len(l))
		for x := range len(l) {
			switch c := l[x]; c {
			case '#':
			case '.':
				dm[y][x] = 1<<len(shapes) - 1
			default:
				dm[y][x] = 1 << strings.IndexByte(shapes, c)
			}
		}
	}
	return dm
}

// links returns the directions some shape in v connects to, and those all of them do.
// An empty domain (obstruction or off the board) connects nowhere.
func links(v int) (may, must int) {
	must = U | D | L | R
	for i, c := range conns {
		if v>>i&1 == 1 {
			may |= c
			must &= c
		}
	}
	return may, must & may
}

// prune drops shapes from (x, y) that some neighbor cannot agree with.
func prune(dm [][]int, x, y int) bool {
	old := dm[y][x]
	for d, dl := range deltas {
		nx, ny, v := x+dl[0], y+dl[1], 0
		if ny >= 0 && ny < len(dm) && nx >= 0 && nx < len(dm[ny]) {
			v = dm[ny][nx]
		}
		may, must := links(v)
		for i, c := range conns {
			if c&d != 0 && may&opp[d] == 0 || c&d == 0 && must&opp[d] != 0 {
				dm[y][x] &^= 1 << i
			}
		}
	}
	return dm[y][x] != old
}

// deduce prunes until nothing changes, reporting false if a trace runs out of shapes.
func deduce(dm [][]int) bool {
	for ch := true; ch; {
		ch = false
		for y := range dm {
			for x := range dm[y] {
				if dm[y][x] != 0 && prune(dm, x, y) {
					if dm[y][x] == 0 {
						return false
					}
					ch = true
				}
			}
		}
	}
	return true
}

// printTime sums the print time of every trace whose shape is known.
func printTime(dm [][]int) int {
	t := 0
	for y := range dm {
		for x, v := range dm[y] {
			if bits.OnesCount(uint(v)) == 1 {
				t += costs[bits.TrailingZeros(uint(v))] * (1 + y + 1000*x)
			}
		}
	}
	return t
}

func partOne() {
	dm := initDomains(readBoard())
	deduce(dm)
	fmt.Println(printTime(dm))
}
