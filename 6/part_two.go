package main

import "fmt"

type Point struct {
	x int
	y int
}

func findDists(adj map[string][]string, s string) map[string]int {
	dists := map[string]int{s: 0}
	q := []string{s}
	for i := 0; i < len(q); i++ {
		for _, v := range adj[q[i]] {
			if _, ok := dists[v]; !ok {
				dists[v] = dists[q[i]] + 1
				q = append(q, v)
			}
		}
	}
	return dists
}

// each ordered pair of adjacent corners a, b gives one orientation of the grid,
// with a at the origin and b along the x axis
func locate(adj map[string][]string, p1, p2, p3 Point, id string) Point {
	var ds []map[string]int
	var cs []string
	for k, v := range adj {
		if len(v) == 2 {
			cs = append(cs, k)
			ds = append(ds, findDists(adj, k))
		}
	}

	w := min(ds[0][cs[1]], ds[0][cs[2]])
	for _, a := range ds {
		for j, b := range ds {
			if a[cs[j]] != w {
				continue
			}
			// position of light k, shifted so that light 1 is at p1
			pos := func(k string) Point {
				y := (a[k] + b[k] - a["1"] - b["1"]) / 2
				return Point{p1.x + a[k] - a["1"] - y, p1.y + y}
			}
			if pos("2") == p2 && pos("3") == p3 {
				return pos(id)
			}
		}
	}
	panic("no orientation fits")
}

func partTwo() {
	p := locate(parse(), Point{47, 30}, Point{29, 59}, Point{56, 35}, "2026")
	fmt.Printf("%d,%d\n", p.x, p.y)
}
