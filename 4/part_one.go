package main

import (
	"fmt"
	"os"
	"strings"
)

func readCodes() []string {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	return strings.Split(strings.TrimSpace(string(f)), "\n")
}

// fits reports whether repeating some p-length instruction list can produce s.
func fits(s string, p int) bool {
	c := make([]byte, p)
	for i := range len(s) {
		if s[i] == '?' {
			continue
		}
		if c[i%p] == 0 {
			c[i%p] = s[i]
		} else if c[i%p] != s[i] {
			return false
		}
	}
	return true
}

func findPeriod(s string) int {
	for p := 1; p < len(s); p++ {
		if fits(s, p) {
			return p
		}
	}
	return len(s)
}

func partOne() {
	n := 0
	for _, s := range readCodes() {
		n += findPeriod(s)
	}
	fmt.Println(n)
}
