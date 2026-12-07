package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gammazero/deque"
)

func format(s string) map[int][]int {
	lines := strings.Split(s, "\n")
	result := map[int][]int{}

	for _, line := range lines {
		split := strings.FieldsFunc(line, func(r rune) bool { return r == '-' || r == ',' })
		n, _ := strconv.Atoi(split[0])
		for i := 1; i < len(split); i++ {
			x, _ := strconv.Atoi(split[i])
			result[n] = append(result[n], x)
		}
	}

	return result
}

func getAdjCornersDist(s string) (map[int][]int, []int, map[int]map[int]int) {
	mapping := format(s)

	adj := map[int][]int{}
	for key, ids := range mapping {
		for _, id := range ids {
			adj[key] = append(adj[key], id)
			adj[id] = append(adj[id], key)
		}
	}

	corners := []int{}

	for key := range adj {
		if len(adj[key]) == 2 {
			corners = append(corners, key)
		}
	}

	dist := map[int]map[int]int{}
	for u := range adj {
		dist[u] = map[int]int{}
		for v := range adj {
			dist[u][v] = math.MaxInt16

		}
	}

	for _, i := range corners {
		var dq deque.Deque[int]
		dq.PushBack(i)
		dist[i][i] = 0

		for dq.Len() > 0 {
			u := dq.PopFront()
			for _, v := range adj[u] {
				if dist[i][v] != math.MaxInt16 {
					continue
				}
				dist[i][v] = dist[i][u] + 1
				dq.PushBack(v)
			}
		}
	}
	return adj, corners, dist
}

func part1(s string) int {
	adj, corners, dist := getAdjCornersDist(s)

	for u := range adj {
		if dist[corners[0]][u] == dist[corners[1]][u] && dist[corners[1]][u] == dist[corners[2]][u] && dist[corners[2]][u] == dist[corners[3]][u] {
			return u
		}
	}

	return -1
}

func part2(s string) string {
	adj, corners, dist := getAdjCornersDist(s)

	for i := range corners {
		for j := range corners {
			if i == j {
				continue
			}
			for k := range corners {
				if k == i || k == j {
					continue
				}
				c00 := corners[i]
				cx0 := corners[j]
				c0y := corners[k]

				W, H := dist[c00][cx0]+1, dist[c00][c0y]+1

				x1, y1 := (dist[c00][1]-dist[cx0][1]+W-1)/2, (dist[c00][1]-dist[c0y][1]+H-1)/2
				x2, y2 := (dist[c00][2]-dist[cx0][2]+W-1)/2, (dist[c00][2]-dist[c0y][2]+H-1)/2
				x3, y3 := (dist[c00][3]-dist[cx0][3]+W-1)/2, (dist[c00][3]-dist[c0y][3]+H-1)/2

				if len(adj) == 9 {
					if x1-x2 == 1 && x1-x3 == -1 && x2-x3 == -2 && y1-y2 == -2 && y1-y3 == 0 && y2-y3 == 2 {

						x, y := (dist[c00][7]-dist[cx0][7]+W-1)/2, (dist[c00][7]-dist[c0y][7]+H-1)/2

						return strconv.Itoa(x+11-x1) + "," + strconv.Itoa(y+20-y1)
					}
				} else {
					if x1-x2 == 47-29 && x1-x3 == 47-56 && x2-x3 == 29-56 && y1-y2 == 30-59 && y1-y3 == 30-35 && y2-y3 == 59-35 {

						x, y := (dist[c00][2026]-dist[cx0][2026]+W-1)/2, (dist[c00][2026]-dist[c0y][2026]+H-1)/2

						return strconv.Itoa(x+47-x1) + "," + strconv.Itoa(y+30-y1)
					}
				}
			}
		}
	}

	return ""
}

func main() {
	content, err := os.ReadFile("../../../inputs/2026/day06/test.txt")

	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Test :\n")
	start := time.Now()
	fmt.Printf("\nPart 1 : %v\n", part1(string(content)))
	fmt.Println(time.Since(start))
	start = time.Now()
	fmt.Printf("\nPart 2 : %v\n", part2(string(content)))
	fmt.Println(time.Since(start))

	content, err = os.ReadFile("../../../inputs/2026/day06/input.txt")

	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nInput :\n")
	start = time.Now()
	fmt.Printf("\nPart 1 : %v\n", part1(string(content)))
	fmt.Println(time.Since(start))
	start = time.Now()
	fmt.Printf("\nPart 2 : %v\n", part2(string(content)))
	fmt.Println(time.Since(start))
}
