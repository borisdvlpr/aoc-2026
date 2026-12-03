package main

import "fmt"

type Point struct {
	x int
	y int
}

func isTree(mp []string, x, y int) bool {
	return y >= 0 && y < len(mp) && x >= 0 && x < len(mp[y]) && mp[y][x] == '#'
}

// countRotated walks each square's edges in one rotational direction; exactly one
// of its four edge vectors (a, b) has a > 0 and b >= 0, so each square counts once.
func countRotated(mp []string) int {
	var pts []Point
	for y := range mp {
		for x := range mp[y] {
			if mp[y][x] == '#' {
				pts = append(pts, Point{x, y})
			}
		}
	}
	n := 0
	for _, p := range pts {
		for _, q := range pts {
			a, b := q.x-p.x, q.y-p.y
			if a <= 0 || b < 0 {
				continue
			}
			if isTree(mp, q.x-b, q.y+a) && isTree(mp, p.x-b, p.y+a) {
				n++
			}
		}
	}
	return n
}

func partTwo() {
	fmt.Println(countRotated(readMap()))
}
