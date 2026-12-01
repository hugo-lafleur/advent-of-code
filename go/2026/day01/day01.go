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

func format(s string) []int {
	lines := strings.Split(s, "\n")
	result := []int{}
	for i := range lines {
		n, _ := strconv.Atoi(lines[i])
		result = append(result, n)
	}
	return result
}

func getCounter(s string) [][2]int {
	IDs := format(s)
	freq := map[int]int{}

	for _, id := range IDs {
		freq[id]++
	}

	counter := [][2]int{}

	for id, val := range freq {
		counter = append(counter, [2]int{id, val})
	}

	return counter
}

func part1(s string) int {
	counter := getCounter(s)

	slices.SortFunc(counter, func(a, b [2]int) int { return b[1] - a[1] })

	return counter[0][0] * counter[1][0] * counter[2][0]
}

func part2(s string) int {
	counter := getCounter(s)

	slices.SortFunc(counter, func(a, b [2]int) int { return a[1] - b[1] })

	return counter[0][0] * counter[1][0] * counter[2][0]
}

func main() {
	content, err := os.ReadFile("../../../inputs/2026/day01/test.txt")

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

	content, err = os.ReadFile("../../../inputs/2026/day01/input.txt")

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
