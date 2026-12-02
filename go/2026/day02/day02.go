package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func part1(s string) int {
	program := []byte(s)
	pattern := map[byte]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	result := 0

	for _, char := range program {
		if pattern[char] <= result%6 {
			result += 6 - (result % 6) + pattern[char]
		} else {
			result += pattern[char] - (result % 6)
		}
	}

	return result
}

func part2(s string) int {
	program := []byte(s)
	freq := map[byte]int{}

	for _, char := range program {
		freq[char]++
	}
	newProgram := ""
	newProgram += strings.Repeat("r", freq['r'])
	newProgram += strings.Repeat("v", freq['v'])
	newProgram += strings.Repeat("b", freq['b'])
	newProgram += strings.Repeat("g", freq['g'])
	newProgram += strings.Repeat("y", freq['y'])
	newProgram += strings.Repeat("o", freq['o'])

	return part1(newProgram)
}

func main() {
	content, err := os.ReadFile("../../../inputs/2026/day02/test.txt")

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

	content, err = os.ReadFile("../../../inputs/2026/day02/input.txt")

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
