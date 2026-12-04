package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

func format(s string) []string {
	return strings.Split(s, "\n")
}

func format2(s string) string {
	lines := strings.Split(s, "\n")
	return strings.Join(lines, "")
}

func instructionsMatche(instructions []string) bool {
	colors := make([]map[byte]bool, len(instructions[0]))
	for i := range colors {
		colors[i] = make(map[byte]bool)
	}

	for _, instruction := range instructions {
		for i := range instruction {
			if instruction[i] == '?' {
				continue
			}
			colors[i][instruction[i]] = true
			if len(colors[i]) > 1 {
				return false
			}
		}
	}

	return true
}

func testLen(barcode string, l int) bool {
	n := len(barcode)
	instructions := []string{}
	for i := 0; i < n; i += l {
		instructions = append(instructions, barcode[i:min(i+l, n)])
	}
	if instructionsMatche(instructions) {
		return true
	}
	return false
}

func part1(s string) int {
	barcodes := format(s)
	result := 0

	for _, barcode := range barcodes {
		n := len(barcode)
		for l := 1; l <= n; l++ {
			if testLen(barcode, l) {
				result += l
				break
			}
		}
	}

	return result
}

func part2(s string) int {
	return part1(format2(s))
}

func main() {
	content, err := os.ReadFile("../../../inputs/2026/day04/test.txt")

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

	content, err = os.ReadFile("../../../inputs/2026/day04/input.txt")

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
