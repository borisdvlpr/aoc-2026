package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Range struct {
	lo int
	hi int
}

func add(m map[Range]int, r Range, n int) {
	if r.lo <= r.hi {
		m[r] += n
	}
}

// track ranges of acc values, each with how many starting IDs land in it
func partTwo() {
	f := must(os.ReadFile("input.txt"))
	rs := map[Range]int{{-1 << 60, 1 << 60}: 1}
	for l := range strings.SplitSeq(strings.TrimSpace(string(f)), "\n") {
		fs := strings.Fields(l)
		nxt := map[Range]int{}
		for r, n := range rs {
			// split off the part that fails the condition, it stays as is
			if len(fs) == 9 {
				y := must(strconv.Atoi(fs[8]))
				if fs[7] == "<" {
					add(nxt, Range{max(r.lo, y), r.hi}, n)
					r.hi = min(r.hi, y-1)
				} else {
					add(nxt, Range{r.lo, min(r.hi, y)}, n)
					r.lo = max(r.lo, y+1)
				}
			}
			if fs[2] == "acc" {
				x := must(strconv.Atoi(fs[4]))
				add(nxt, Range{r.lo + x, r.hi + x}, n)
			} else {
				x := must(strconv.Atoi(fs[2]))
				add(nxt, Range{x - r.hi, x - r.lo}, n)
			}
		}
		rs = nxt
	}
	n := 0
	for r, c := range rs {
		if r.lo <= 2026 && 2026 <= r.hi {
			n += c
		}
	}
	fmt.Println(n)
}
