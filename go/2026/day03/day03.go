package main

import (
	"fmt"
	"log"
	"math/cmplx"
	"os"
	"strings"
	"time"
)

func format(s string) [][]byte {
	lines := strings.Split(s, "\n")
	result := make([][]byte, len(lines))
	for i := range lines {
		result[i] = []byte(lines[i])
	}
	return result
}

func part1(s string) int {
	grid := format(s)
	m, n := len(grid), len(grid[0])
	result := 0
	for i := range m {
		for j := range n {
			for l := 1; l < max(m, n); l++ {
				if i+l < m && j+l < n {
					if grid[i][j] == '#' && grid[i+l][j] == '#' && grid[i][j+l] == '#' && grid[i+l][j+l] == '#' {
						result++
					}
				}
			}
		}
	}
	return result
}

func part2(s string) int {
	grid := format(s)
	m, n := len(grid), len(grid[0])

	list := []complex128{}

	for i := range m {
		for j := range n {
			if grid[i][j] == '#' {
				list = append(list, complex(float64(j), float64(i)))
			}
		}
	}

	result := 0
	for i := range list {
		for j := i + 1; j < len(list); j++ {
			for k := j + 1; k < len(list); k++ {
				a, b, c := list[i], list[j], list[k]

				if cmplx.Abs(a-b) != cmplx.Abs(a-c) {

					continue
				}

				d := b + c - a
				x, y := int(imag(d)), int(real(d))

				if cmplx.Abs(a-d) != cmplx.Abs(b-c) {
					continue
				}

				if x < 0 || y < 0 || x >= m || y >= n {
					continue
				}
				if grid[x][y] == '#' {
					result++
				}
			}
		}
	}

	return result
}

func main() {
	content, err := os.ReadFile("../../../inputs/2026/day03/test.txt")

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

	content, err = os.ReadFile("../../../inputs/2026/day03/input.txt")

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
