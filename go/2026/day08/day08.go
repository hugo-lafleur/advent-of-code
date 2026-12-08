package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func format(s string) (string, int, int) {
	lines := strings.Split(s, "\n")
	seed, start, length := "", 0, 0
	for i := range lines {
		split := strings.Fields(lines[i])
		switch i {
		case 0:
			seed = split[1]
		case 1:
			n, _ := strconv.Atoi(split[2])
			start = n
		case 2:
			n, _ := strconv.Atoi(split[2])
			length = n
		}
	}
	return seed, start, length
}

func part1(s string) string {
	seed, start, length := format(s)
	array := []byte(seed)

	for N := 1; len(array) < start+length; N++ {
		toAdd := slices.Clone(array[N-1 : 2*N-1])
		slices.Reverse(toAdd)
		array = append(array, toAdd...)
	}
	return string(array[start-1 : start+length-1])
}

func solve(seed string, idx int) int {
	if idx < len(seed) {
		return idx
	}
	idx -= len(seed)
	steps := 1

	for (steps+1)*steps/2 <= idx {
		steps++
	}
	steps--

	return solve(seed, 2*steps+(steps+1)*steps/2-idx)
}

func part2(s string) string {
	seed, start, length := format(s)
	start += 100000000000000
	result := make([]byte, length)
	for i := range result {
		result[i] = seed[solve(seed, start+i-1)]
	}
	return string(result)
}

func main() {
	content, err := os.ReadFile("../../../inputs/2026/day08/test.txt")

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

	content, err = os.ReadFile("../../../inputs/2026/day08/input.txt")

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
