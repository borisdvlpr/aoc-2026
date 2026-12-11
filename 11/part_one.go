package main

import (
	"fmt"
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

func run(lns []string, acc int) int {
	for _, l := range lns {
		f := strings.Fields(l)
		if len(f) == 9 {
			y := must(strconv.Atoi(f[8]))
			if (f[7] == "<" && acc >= y) || (f[7] == ">" && acc <= y) {
				continue
			}
		}
		if f[2] == "acc" {
			acc += must(strconv.Atoi(f[4]))
		} else {
			acc = must(strconv.Atoi(f[2])) - acc
		}
	}
	return acc
}

func partOne() {
	f := must(os.ReadFile("input.txt"))
	lns := strings.Split(strings.TrimSpace(string(f)), "\n")
	fmt.Println(run(lns, 2026))
}
