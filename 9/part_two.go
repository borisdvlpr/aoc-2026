package main

import (
	"fmt"
	"math/bits"
	"slices"
)

// drop removes every shape connecting in direction d from domain v.
func drop(v, d int) int {
	for i, c := range conns {
		if c&d != 0 {
			v &^= 1 << i
		}
	}
	return v
}

// walk follows fixed connections from (x, y), leaving by d, until a loose end or back to the start.
func walk(dm [][]int, seen [][]bool, x, y, d int) (int, int, int) {
	sx, sy, n := x, y, 1
	seen[y][x] = true
	for {
		x, y = x+deltas[d][0], y+deltas[d][1]
		if x == sx && y == sy {
			return x, y, n
		}
		seen[y][x] = true
		n++
		_, m := links(dm[y][x])
		m &^= opp[d]
		if m == 0 {
			return x, y, n
		}
		d = m
	}
}

// cutLoops forbids links that would close a loop shorter than the whole board.
// It returns -1 on a contradiction, 1 if a domain changed and 0 otherwise.
func cutLoops(dm [][]int, total int) int {
	seen := make([][]bool, len(dm))
	for y := range dm {
		seen[y] = make([]bool, len(dm[y]))
	}
	r := 0
	for y := range dm {
		for x, v := range dm[y] {
			_, m := links(v)
			if seen[y][x] || bits.OnesCount(uint(m)) != 1 {
				continue
			}
			ex, ey, n := walk(dm, seen, x, y, m)
			if n == total {
				continue
			}
			for d, dl := range deltas {
				if ex+dl[0] == x && ey+dl[1] == y && dm[ey][ex] != drop(dm[ey][ex], d) {
					dm[ey][ex] = drop(dm[ey][ex], d)
					dm[y][x] = drop(dm[y][x], opp[d])
					r = 1
				}
			}
		}
	}
	for y := range dm {
		for x, v := range dm[y] {
			_, m := links(v)
			if !seen[y][x] && bits.OnesCount(uint(m)) == 2 {
				if _, _, n := walk(dm, seen, x, y, m&-m); n < total {
					return -1
				}
			}
		}
	}
	return r
}

func propagate(dm [][]int, total int) bool {
	for {
		if !deduce(dm) {
			return false
		}
		switch cutLoops(dm, total) {
		case -1:
			return false
		case 0:
			return true
		}
	}
}

func solve(dm [][]int, total int) [][]int {
	if !propagate(dm, total) {
		return nil
	}
	bx, by, bc := -1, -1, len(conns)+1
	for y := range dm {
		for x, v := range dm[y] {
			if c := bits.OnesCount(uint(v)); c > 1 && c < bc {
				bx, by, bc = x, y, c
			}
		}
	}
	if bx < 0 {
		return dm
	}
	for i := range conns {
		if dm[by][bx]>>i&1 == 0 {
			continue
		}
		c := make([][]int, len(dm))
		for y := range dm {
			c[y] = slices.Clone(dm[y])
		}
		c[by][bx] = 1 << i
		if r := solve(c, total); r != nil {
			return r
		}
	}
	return nil
}

func partTwo() {
	dm := initDomains(readBoard())
	total := 0
	for y := range dm {
		for _, v := range dm[y] {
			if v != 0 {
				total++
			}
		}
	}
	fmt.Println(printTime(solve(dm, total)))
}
