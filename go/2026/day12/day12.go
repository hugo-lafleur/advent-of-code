package main

import (
	"container/heap"
	"fmt"
	"log"
	"math"
	"os"
	"strings"
	"time"
)

var dirs = []complex128{1, -1, 1i, -1i}

var patterns map[string][]string
var grids map[string]map[complex128]bool
var SIZE int

var cache = map[cacheType]map[complex128][]edge{}

type cacheType struct {
	name  string
	depth int
}

type edge struct {
	to   complex128
	cost int
}

type PriorityQueue []edge

func (pq PriorityQueue) Len() int { return len(pq) }
func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].cost < pq[j].cost
}
func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}
func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(edge))
}
func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func format(s string) map[string][][]string {
	rooms := strings.Split(s, "\n\n\n")
	result := map[string][][]string{}
	for _, room := range rooms {
		split := strings.Split(room, "\n\n")
		r := string(split[0][6])
		result[r] = append(result[r], strings.Split(split[1], "\n"))
		result[r] = append(result[r], strings.Split(split[2], "\n"))

	}
	return result
}

func oneEdge(p complex128, size int) bool {
	return real(p) == 0 || real(p) == float64(size-1) || imag(p) == 0 || imag(p) == float64(size-1)
}

func dijkstra(start complex128, adj func(p complex128) []edge) map[complex128]int {
	pq := &PriorityQueue{}
	heap.Push(pq, edge{start, 0})
	dists := map[complex128]int{}

	for pq.Len() != 0 {
		curr := heap.Pop(pq).(edge)

		if _, ok := dists[curr.to]; !ok {
			dists[curr.to] = curr.cost
			for _, next := range adj(curr.to) {
				heap.Push(pq, edge{next.to, curr.cost + next.cost})
			}
		}
	}

	return dists
}

func alldijkstra(endpoints map[complex128]bool, adj func(p complex128) []edge) map[complex128][]edge {
	result := map[complex128][]edge{}

	for start := range endpoints {
		dists := dijkstra(start, adj)
		for p := range dists {
			if endpoints[p] && p != start {
				result[start] = append(result[start], edge{p, dists[p]})
			}
		}
	}

	return result
}

func getGraph(name string, depth int) map[complex128][]edge {
	if cached, ok := cache[cacheType{name: name, depth: depth}]; ok {
		return cached
	}

	if depth == 0 {
		grid := grids[name]

		adj := func(p complex128) []edge {
			result := []edge{}
			for _, dir := range dirs {
				next := p + dir
				if grid[next] {
					result = append(result, edge{next, 1})
				}
			}
			return result
		}

		endpoints := map[complex128]bool{}
		for p := range grid {
			if oneEdge(p, SIZE) {
				endpoints[p] = true
			}
		}
		result := alldijkstra(endpoints, adj)
		cache[cacheType{name: name, depth: depth}] = result
		return result
	}
	size := 1
	for range depth {
		size *= SIZE
	}
	graph := map[complex128][]edge{}

	for x := range SIZE {
		for y := range SIZE {
			offset := complex(float64(size*x), float64(size*y))
			subGraph := getGraph(string(patterns[name][x][y]), depth-1)

			for key1 := range subGraph {
				for _, e := range subGraph[key1] {
					graph[offset+key1] = append(graph[offset+key1], edge{offset + e.to, e.cost})
				}
			}
		}
	}

	for p := range graph {
		for _, dir := range dirs {
			if _, ok := graph[p+dir]; ok {
				graph[p] = append(graph[p], edge{p + dir, 1})
			}
		}
	}

	endpoints := map[complex128]bool{}
	for p := range graph {
		if oneEdge(p, size*SIZE) {
			endpoints[p] = true
		}
	}

	result := alldijkstra(endpoints, func(p complex128) []edge { return graph[p] })
	cache[cacheType{name: name, depth: depth}] = result

	return result

}

func part1(s string) int {
	f := format(s)
	patterns = map[string][]string{}
	grids = map[string]map[complex128]bool{}
	cache = map[cacheType]map[complex128][]edge{}
	for key := range f {
		patterns[key] = f[key][0]
		SIZE = len(patterns[key])
		g := f[key][1]
		grids[key] = map[complex128]bool{}
		for i := range g {
			for j := range g[i] {
				if g[i][j] != '#' {
					grids[key][complex(float64(i), float64(j))] = true
				}
			}
		}
	}

	graph := getGraph("T", 9)
	result := math.MaxInt

	for p := range graph {
		for _, e := range graph[p] {
			if imag(p) == 0 && imag(e.to) == math.Pow(float64(SIZE), 10)-1 {
				result = min(e.cost)
			}
		}
	}
	return result
}

func main() {
	content, err := os.ReadFile("../../../inputs/2026/day12/test.txt")

	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Test :\n")
	start := time.Now()
	fmt.Printf("\nPart 1 : %v\n", part1(string(content)))
	fmt.Println(time.Since(start))
	content, err = os.ReadFile("../../../inputs/2026/day12/input.txt")

	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nInput :\n")
	start = time.Now()
	fmt.Printf("\nPart 1 : %v\n", part1(string(content)))
	fmt.Println(time.Since(start))
}
