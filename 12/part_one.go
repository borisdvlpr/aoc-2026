package main

import (
	"container/heap"
	"fmt"
	"math"
	"os"
	"strings"
)

const inf = math.MaxInt

type room struct {
	rec []string
	mun []string
}

// doors are indexed N=0 E=1 S=2 W=3, each in the middle of its wall
type doors [4][4]int

func parse() map[byte]room {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	rms := map[byte]room{}
	for _, c := range strings.Split(string(f), "Room ")[1:] {
		l := strings.Fields(c)
		n := (len(l) - 1) / 2
		rms[c[1]] = room{l[1 : n+1], l[n+1:]}
	}
	return rms
}

type edge struct {
	to int
	w  int
}

type pq [][2]int

func (q pq) Len() int           { return len(q) }
func (q pq) Less(i, j int) bool { return q[i][0] < q[j][0] }
func (q pq) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *pq) Push(x any)        { *q = append(*q, x.([2]int)) }
func (q *pq) Pop() any {
	o := *q
	x := o[len(o)-1]
	*q = o[:len(o)-1]
	return x
}

func dijkstra(adj [][]edge, src int) []int {
	dist := make([]int, len(adj))
	for i := range dist {
		dist[i] = inf
	}
	dist[src] = 0
	q := &pq{{0, src}}
	for q.Len() > 0 {
		c := heap.Pop(q).([2]int)
		if c[0] > dist[c[1]] {
			continue
		}
		for _, e := range adj[c[1]] {
			if d := c[0] + e.w; d < dist[e.to] {
				dist[e.to] = d
				heap.Push(q, [2]int{d, e.to})
			}
		}
	}
	return dist
}

func expand(g []string, rms map[byte]doors) doors {
	n, h := len(g), len(g)/2
	id := func(y, x, s int) int {
		return (y*n+x)*4 + s
	}
	adj := make([][]edge, n*n*4)
	link := func(a, b int) {
		adj[a] = append(adj[a], edge{b, 1})
		adj[b] = append(adj[b], edge{a, 1})
	}

	for y := range n {
		for x := range n {
			// cells missing from rms (walls) keep their doors unconnected
			if r, ok := rms[g[y][x]]; ok {
				for a := range 4 {
					for b := range 4 {
						if a != b && r[a][b] != inf {
							adj[id(y, x, a)] = append(adj[id(y, x, a)], edge{id(y, x, b), r[a][b]})
						}
					}
				}
			}
			if x+1 < n {
				link(id(y, x, 1), id(y, x+1, 3))
			}
			if y+1 < n {
				link(id(y, x, 2), id(y+1, x, 0))
			}
		}
	}

	ids := [4]int{id(0, h, 0), id(h, n-1, 1), id(n-1, h, 2), id(h, 0, 3)}
	var r doors
	for i, a := range ids {
		dist := dijkstra(adj, a)
		for j, b := range ids {
			r[i][j] = dist[b]
		}
	}
	return r
}

func partOne() {
	rms := parse()
	lvl := map[byte]doors{}
	for c, r := range rms {
		lvl[c] = expand(r.mun, map[byte]doors{'.': {}})
	}

	for range 9 {
		nxt := map[byte]doors{}
		for c, r := range rms {
			nxt[c] = expand(r.rec, lvl)
		}
		lvl = nxt
	}
	fmt.Println(lvl['T'][3][1])
}
