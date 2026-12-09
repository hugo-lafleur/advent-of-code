package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/gammazero/deque"
)

var allowUp = []byte{'|', 'F', '7'}
var allowDown = []byte{'|', 'L', 'J'}
var allowLeft = []byte{'-', 'L', 'F'}
var allowRight = []byte{'-', '7', 'J'}

var blockUp = []byte{'-', 'L', 'J', '#'}
var blockDown = []byte{'-', 'F', '7', '#'}
var blockLeft = []byte{'|', '7', 'J', '#'}
var blockRight = []byte{'|', 'F', 'L', '#'}

func format(s string) [][]byte {
	lines := strings.Split(s, "\n")
	grid := make([][]byte, len(lines))
	for i, line := range lines {
		grid[i] = []byte(line)
	}
	return grid
}

func printGrid(grid [][]byte) {
	for i := range grid {
		fmt.Println(string(grid[i]))
	}
	fmt.Println()
}

func gridCost(grid [][]byte) int {
	result := 0
	for i := range grid {
		for j := range grid {
			switch grid[i][j] {
			case '|':
				result += 2 * (1 + i + 1000*j)
			case '-':
				result += 3 * (1 + i + 1000*j)
			case 'F':
				result += 5 * (1 + i + 1000*j)
			case '7':
				result += 7 * (1 + i + 1000*j)
			case 'L':
				result += 11 * (1 + i + 1000*j)
			case 'J':
				result += 13 * (1 + i + 1000*j)
			}
		}
	}
	return result
}

func fillGrid(grid [][]byte) [][]byte {
	m, n := len(grid), len(grid[0])

	for {
		change := false

		for i := range m {
			for j := range n {
				if grid[i][j] != '.' {
					continue
				}

				//Corners
				if (i == 0 || slices.Contains(blockUp, grid[i-1][j])) && (j == 0 || slices.Contains(blockLeft, grid[i][j-1])) {
					grid[i][j] = 'F'
					change = true
				}
				if (i == 0 || slices.Contains(blockUp, grid[i-1][j])) && (j == n-1 || slices.Contains(blockRight, grid[i][j+1])) {
					grid[i][j] = '7'
					change = true
				}
				if (i == m-1 || slices.Contains(blockDown, grid[i+1][j])) && (j == 0 || slices.Contains(blockLeft, grid[i][j-1])) {
					grid[i][j] = 'L'
					change = true
				}
				if (i == m-1 || slices.Contains(blockDown, grid[i+1][j])) && (j == n-1 || slices.Contains(blockRight, grid[i][j+1])) {
					grid[i][j] = 'J'
					change = true
				}

				//Vertical
				if i > 0 && i < m-1 && slices.Contains(allowUp, grid[i-1][j]) && slices.Contains(allowDown, grid[i+1][j]) {
					grid[i][j] = '|'
					change = true
				}

				if (j == 0 || slices.Contains(blockLeft, grid[i][j-1])) && (j == n-1 || slices.Contains(blockRight, grid[i][j+1])) {
					grid[i][j] = '|'
					change = true
				}

				//Horizontal
				if j > 0 && j < n-1 && slices.Contains(allowLeft, grid[i][j-1]) && slices.Contains(allowRight, grid[i][j+1]) {
					grid[i][j] = '-'
					change = true
				}

				if (i == 0 || slices.Contains(blockUp, grid[i-1][j])) && (i == m-1 || slices.Contains(blockDown, grid[i+1][j])) {
					grid[i][j] = '-'
					change = true
				}

				//F
				if i < m-1 && j < n-1 && slices.Contains(allowDown, grid[i+1][j]) && slices.Contains(allowRight, grid[i][j+1]) {
					grid[i][j] = 'F'
					change = true
				}

				//7
				if i < m-1 && j > 0 && slices.Contains(allowDown, grid[i+1][j]) && slices.Contains(allowLeft, grid[i][j-1]) {
					grid[i][j] = '7'
					change = true
				}
				//L
				if i > 0 && j < n-1 && slices.Contains(allowUp, grid[i-1][j]) && slices.Contains(allowRight, grid[i][j+1]) {
					grid[i][j] = 'L'
					change = true
				}
				//J
				if i > 0 && j > 0 && slices.Contains(allowUp, grid[i-1][j]) && slices.Contains(allowLeft, grid[i][j-1]) {
					grid[i][j] = 'J'
					change = true
				}
			}
		}
		if !change {
			break
		}
	}
	return grid
}
func part1(s string) int {
	grid := format(s)

	return gridCost(fillGrid(grid))
}

func isGridFull(grid *[][]byte) bool {
	m, n := len(*grid), len((*grid)[0])
	for i := range m {
		for j := range n {
			if (*grid)[i][j] == '.' {
				return false
			}
		}
	}
	return true
}

func isGridValid(grid *[][]byte) bool {
	m, n := len(*grid), len((*grid)[0])
	for j := range n {
		for i := range m - 1 {
			if (slices.Contains(allowUp, (*grid)[i][j]) && slices.Contains(blockDown, (*grid)[i+1][j])) ||
				(slices.Contains(blockUp, (*grid)[i][j]) && slices.Contains(allowDown, (*grid)[i+1][j])) {
				//fmt.Println("|", i, j)
				return false
			}
		}
	}
	for i := range m {
		for j := range n - 1 {
			if (slices.Contains(allowLeft, (*grid)[i][j]) && slices.Contains(blockRight, (*grid)[i][j+1])) ||
				(slices.Contains(blockLeft, (*grid)[i][j]) && slices.Contains(allowRight, (*grid)[i][j+1])) {
				//fmt.Println("-", i, j)
				return false
			}
		}
	}
	return noLoop(grid)
}

func numbersOfObstructions(grid *[][]byte) int {
	result := 0
	m, n := len(*grid), len((*grid)[0])
	for i := range m {
		for j := range n {
			if (*grid)[i][j] == '#' {
				result++
			}
		}
	}
	return result
}

func dfsLoop(grid *[][]byte, p [2]int, visited *map[[2]int]bool) bool {
	m, n := len(*grid), len((*grid)[0])

	if (*visited)[p] {
		return false
	}

	var stack deque.Deque[[2]int]
	stack.PushBack(p)
	(*visited)[p] = true
	foundEmpty := false

	for stack.Len() != 0 {
		curr := stack.PopFront()

		x, y := curr[0], curr[1]

		switch (*grid)[x][y] {
		case '.':
			foundEmpty = true
			(*visited)[curr] = false
		case '|':
			for _, next := range [][2]int{{x - 1, y}, {x + 1, y}} {
				if !(*visited)[next] {
					stack.PushBack(next)
					(*visited)[next] = true
				}
			}
		case '-':
			for _, next := range [][2]int{{x, y - 1}, {x, y + 1}} {
				if !(*visited)[next] {
					stack.PushBack(next)
					(*visited)[next] = true
				}
			}
		case 'F':
			for _, next := range [][2]int{{x, y + 1}, {x + 1, y}} {
				if !(*visited)[next] {
					stack.PushBack(next)
					(*visited)[next] = true
				}
			}
		case '7':
			for _, next := range [][2]int{{x, y - 1}, {x + 1, y}} {
				if !(*visited)[next] {
					stack.PushBack(next)
					(*visited)[next] = true
				}
			}
		case 'L':
			for _, next := range [][2]int{{x - 1, y}, {x, y + 1}} {
				if !(*visited)[next] {
					stack.PushBack(next)
					(*visited)[next] = true
				}
			}
		case 'J':
			for _, next := range [][2]int{{x - 1, y}, {x, y - 1}} {
				if !(*visited)[next] {
					stack.PushBack(next)
					(*visited)[next] = true
				}
			}
		}
	}

	if foundEmpty {
		return false
	}

	if len(*visited)+numbersOfObstructions(grid) == m*n {
		return false
	}

	//fmt.Println(p)
	//	printGrid(*grid)
	return true
}

func noLoop(grid *[][]byte) bool {
	m, n := len(*grid), len((*grid)[0])
	visited := make(map[[2]int]bool)
	for i := range m {
		for j := range n {
			char := (*grid)[i][j]
			if char != '.' && char != '#' && dfsLoop(grid, [2]int{i, j}, &visited) {
				//printGrid(*grid)
				//fmt.Println(visited)
				return false
			}
		}
	}

	return true
}

func gridToString(grid *[][]byte) string {
	result := []byte{}
	for i := range *grid {
		result = append(result, (*grid)[i]...)
	}
	return string(result)
}

func backtrack(grid *[][]byte) bool {
	if isGridFull(grid) {
		return true
	}

	//	printGrid(*grid)

	m, n := len(*grid), len((*grid)[0])

	for i := range m {
		for j := range n {
			if (*grid)[i][j] == '.' {
				fmt.Println(i, j)
				if i > 0 && i < m-1 && !slices.Contains(blockUp, (*grid)[i-1][j]) && !slices.Contains(blockDown, (*grid)[i+1][j]) {
					(*grid)[i][j] = '|'
					if isGridValid(grid) && backtrack(grid) {
						return true
					}
					(*grid)[i][j] = '.'
				}

				if j > 0 && j < n-1 && !slices.Contains(blockLeft, (*grid)[i][j-1]) && !slices.Contains(blockRight, (*grid)[i][j+1]) {
					(*grid)[i][j] = '-'
					if isGridValid(grid) && backtrack(grid) {
						return true
					}
					(*grid)[i][j] = '.'
				}

				//F
				if i < m-1 && j < n-1 && !slices.Contains(blockDown, (*grid)[i+1][j]) && !slices.Contains(blockRight, (*grid)[i][j+1]) {
					(*grid)[i][j] = 'F'
					if isGridValid(grid) && backtrack(grid) {
						return true
					}
					(*grid)[i][j] = '.'
				}

				//7
				if i < m-1 && j > 0 && !slices.Contains(blockDown, (*grid)[i+1][j]) && !slices.Contains(blockLeft, (*grid)[i][j-1]) {
					(*grid)[i][j] = '7'
					if isGridValid(grid) && backtrack(grid) {
						return true
					}
					(*grid)[i][j] = '.'
				}
				//L
				if i > 0 && j < n-1 && !slices.Contains(blockUp, (*grid)[i-1][j]) && !slices.Contains(blockRight, (*grid)[i][j+1]) {
					(*grid)[i][j] = 'L'
					if isGridValid(grid) && backtrack(grid) {
						return true
					}
					(*grid)[i][j] = '.'
				}
				//J
				if i > 0 && j > 0 && !slices.Contains(blockUp, (*grid)[i-1][j]) && !slices.Contains(blockLeft, (*grid)[i][j-1]) {
					(*grid)[i][j] = 'J'
					if isGridValid(grid) && backtrack(grid) {
						return true
					}
					(*grid)[i][j] = '.'
				}
				return false
			}
		}
	}
	return false
}

func part2(s string) int {
	grid := fillGrid(format(s))
	backtrack(&grid)
	//printGrid(grid)
	return gridCost(grid)
}

func main() {
	content, err := os.ReadFile("../../../inputs/2026/day09/test.txt")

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

	content, err = os.ReadFile("../../../inputs/2026/day09/input.txt")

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
