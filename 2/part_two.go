package main

import (
	"fmt"
	"os"
	"strings"
)

func travelFar(prog string) int {
	cnt := make([]int, 6)
	for _, r := range prog {
		cnt[strings.IndexRune("roygbv", r)]++
	}

	d, p := 0, 0
	for range prog {
		// colors p, p-1, p-2, ... give distances 6, 5, 4, ...
		for k := range 6 {
			c := (p - k + 6) % 6
			if cnt[c] > 0 {
				cnt[c]--
				d += 6 - k
				p = c
				break
			}
		}
	}
	return d
}

func partTwo() {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(travelFar(strings.TrimSpace(string(f))))
}
