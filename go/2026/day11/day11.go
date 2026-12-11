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

func format(s string) [][]string {
	lines := strings.Split(s, "\n")
	result := make([][]string, len(lines))
	for i, line := range lines {
		result[i] = strings.Fields(line)
	}
	return result
}

func applyInstruction(acc int, instr []string) int {
	result := 0
	n := 0
	if instr[2] == "acc" {
		n, _ = strconv.Atoi(instr[4])
		result = acc + n
	} else if instr[4] == "acc" {
		n, _ = strconv.Atoi(instr[2])
		result = n - acc
	}

	if len(instr) > 6 {
		a, _ := strconv.Atoi(instr[8])
		switch instr[7] {
		case ">":
			if acc > a {
				return result
			} else {
				return acc
			}
		case "<":
			if acc < a {
				return result
			} else {
				return acc
			}
		}
	}

	return result
}

func applyProgram(acc int, program [][]string) int {
	for _, line := range program {
		acc = applyInstruction(acc, line)
	}
	return acc
}

func part1(s string) int {
	return applyProgram(2026, format(s))
}

func reverseApply(ranges [2]int, instr []string) [][2]int {
	start, end := 0, 0
	n := 0
	if instr[2] == "acc" {
		n, _ = strconv.Atoi(instr[4])
		start = ranges[0] - n
		end = ranges[1] - n
	} else if instr[4] == "acc" {
		n, _ = strconv.Atoi(instr[2])
		start = n - ranges[1]
		end = n - ranges[0]
	}
	if len(instr) == 5 {
		return [][2]int{{start, end}}
	}

	otherStart, otherEnd := start, end
	start, end = ranges[0], ranges[1]
	if len(instr) > 6 {
		a, _ := strconv.Atoi(instr[8])
		if instr[7] == "<" {
			start = max(a, start)
			otherEnd = min(a-1, otherEnd)
		} else {
			end = min(a, end)
			otherStart = max(a+1, otherStart)
		}
	}

	result := [][2]int{}
	if start <= end {
		result = append(result, [2]int{start, end})
	}
	if otherStart <= otherEnd {
		result = append(result, [2]int{otherStart, otherEnd})
	}
	return result
}

func merge(intervals [][2]int) [][2]int {
	slices.SortFunc(intervals, func(a, b [2]int) int {
		return a[0] - b[0]
	})
	result := [][2]int{intervals[0]}
	for i := 1; i < len(intervals); i++ {
		if intervals[i][0] <= result[len(result)-1][1]+1 {
			result[len(result)-1][1] = max(result[len(result)-1][1], intervals[i][1])
		} else {
			result = append(result, intervals[i])
		}
	}
	return result
}

func part2(s string) int {
	program := format(s)
	ranges := [][2]int{{2026, 2026}}
	for _, p := range slices.Backward(program) {
		nextRanges := [][2]int{}
		for j := range ranges {
			nextRanges = append(nextRanges, reverseApply(ranges[j], p)...)
		}
		ranges = merge(nextRanges)
	}

	result := 0

	for _, r := range ranges {
		result += r[1] - r[0] + 1
	}

	return result
}

func main() {
	content, err := os.ReadFile("../../../inputs/2026/day11/test.txt")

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

	content, err = os.ReadFile("../../../inputs/2026/day11/input.txt")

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
