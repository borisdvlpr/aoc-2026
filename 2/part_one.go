package main

import (
	"fmt"
	"os"
	"strings"
)

func travel(prog string) int {
	d, p := 0, 0
	for _, r := range prog {
		c := strings.IndexRune("roygbv", r)
		d += (c-p+5)%6 + 1
		p = c
	}
	return d
}

func partOne() {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println(travel(strings.TrimSpace(string(f))))
}
