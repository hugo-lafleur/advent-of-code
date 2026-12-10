package main

import (
	"container/heap"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gammazero/deque"
)

func format(s string) [][]string {
	regions := strings.Split(s, "\n\n")
	result := make([][]string, len(regions))

	for i, region := range regions {
		lines := strings.Split(region, "\n")
		for _, line := range lines {
			result[i] = append(result[i], line)
		}
	}
	return result
}

type pos struct {
	x, y int
}

type state struct {
	p            pos
	instructions int
}

func distanceToShelter(region []string) map[pos]int {
	result := make(map[pos]int)

	shelters := []pos{}
	for i := range region {
		for j := range region[i] {
			if region[i][j] == 'S' {
				shelters = append(shelters, pos{i, j})
			}
		}
	}

	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for _, s := range shelters {
		start := state{p: s, instructions: 0}
		var dq deque.Deque[state]
		dq.PushBack(start)
		visited := map[pos]bool{}
		visited[start.p] = true

		for dq.Len() != 0 {
			curr := dq.PopFront()
			result[curr.p] = curr.instructions

			for _, dir := range dirs {
				next := pos{curr.p.x + dir[0], curr.p.y + dir[1]}

				if region[next.x][next.y] == '#' {
					continue
				}

				if !visited[next] {
					dq.PushBack(state{p: next, instructions: curr.instructions + 1})
					visited[next] = true
				}
			}
		}
	}

	return result
}

func solveRegion(region []string) int {
	robots := []pos{}
	for i := range region {
		for j := range region[i] {
			if region[i][j] == '@' {
				robots = append(robots, pos{i, j})
			}

		}
	}

	distance := distanceToShelter(region)
	result := 0

	for _, r := range robots {
		result += distance[r]
	}

	return result
}

func part1(s string) int {
	regions := format(s)
	result := 1
	for _, r := range regions {
		result *= solveRegion(r)
	}
	return result
}

type state2 struct {
	positions    []pos
	instructions int
}

func hash(s state2) [12]int64 {
	result := [12]int64{}
	for i, r := range s.positions {
		result[i] = int64(r.x<<7 + r.y)
	}
	return result
}

var distToShelters map[pos]int

func heuristic(s state2) int {
	result := 0
	for _, p := range s.positions {
		result = max(result, distToShelters[p])
	}
	return result
}

type PriorityQueue []*state2

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].instructions+heuristic(*pq[i]) < heuristic(*pq[j])+pq[j].instructions
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(*state2))
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	node := old[n-1]
	*pq = old[0 : n-1]
	return node
}

func solveRegion2(region []string) int {
	robots := []pos{}
	distToShelters = distanceToShelter(region)
	for i := range region {
		for j := range region[i] {
			if region[i][j] == '@' {
				robots = append(robots, pos{i, j})
			}
		}
	}

	start := state2{positions: robots, instructions: 0}
	queue := &PriorityQueue{&start}
	heap.Init(queue)
	visited := map[[12]int64]int{}
	visited[hash(start)] = 0

	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for queue.Len() != 0 {
		curr := heap.Pop(queue).(*state2)

		if heuristic(*curr) == 0 {

			return curr.instructions
		}

		for _, dir := range dirs {
			nextPositions := make([]pos, len(curr.positions))
			copy(nextPositions, curr.positions)
			nextState := state2{positions: nextPositions, instructions: curr.instructions + 1}

			for i := range nextPositions {
				next := pos{curr.positions[i].x + dir[0], curr.positions[i].y + dir[1]}
				if region[next.x][next.y] == '#' {
					next = curr.positions[i]
				}
				nextState.positions[i] = next
			}

			if val, ok := visited[hash(nextState)]; !ok || val > nextState.instructions {
				heap.Push(queue, &nextState)
				visited[hash(nextState)] = nextState.instructions
			}
		}
	}

	return 0
}

func part2(s string) int {
	regions := format(s)
	result := 1
	for _, r := range regions {
		result *= solveRegion2(r)
	}
	return result
}

func main() {
	content, err := os.ReadFile("../../../inputs/2026/day10/test.txt")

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

	content, err = os.ReadFile("../../../inputs/2026/day10/input.txt")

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
