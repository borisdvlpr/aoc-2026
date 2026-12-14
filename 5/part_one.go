package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func must[T any](a T, err error) T {
	if err != nil {
		panic(err)
	}
	return a
}

func parse() []string {
	f := must(os.ReadFile("input.txt"))
	bts := strings.Fields(string(f))
	for i, b := range bts {
		bts[i] = strings.Trim(b, "[]")
	}
	return bts
}

func press(v int, b string) int {
	s := strconv.Itoa(v)
	switch {
	case b == "oct":
		return must(strconv.Atoi(strconv.FormatInt(int64(v), 8)))
	case b == "bksp":
		return v / 10
	case b[0] == '*':
		return v * must(strconv.Atoi(b[1:]))
	case b[0] == '/':
		return v / must(strconv.Atoi(b[1:]))
	case strings.Contains(b, "->"):
		r := strings.Split(b, "->")
		return must(strconv.Atoi(strings.ReplaceAll(s, r[0], r[1])))
	}
	return must(strconv.Atoi(s + b))
}

func search(n, lim int) int {
	bts := parse()
	seen := map[int]bool{0: true}
	cur, sum := []int{0}, 0
	for ; n > 0 && len(cur) > 0; n-- {
		var nxt []int
		for _, v := range cur {
			for _, b := range bts {
				w := press(v, b)
				if w <= lim && !seen[w] {
					seen[w] = true
					sum += w
					nxt = append(nxt, w)
				}
			}
		}
		cur = nxt
	}
	return sum
}

func partOne() {
	fmt.Println(search(3, math.MaxInt))
}
