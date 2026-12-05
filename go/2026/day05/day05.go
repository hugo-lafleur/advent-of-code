package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gammazero/deque"
)

func press(value int, b string) int {
	result := 0

	if len(b) == 3 {
		n := int(b[1] - '0')
		result = 10*value + n
	}
	if b[1] == '*' {
		n := int(b[2] - '0')
		result = value * n
	}

	if b[1] == '/' {
		n := int(b[2] - '0')
		result = value / n
	}

	if b[2] == '-' {
		str := []byte(strconv.Itoa(value))
		for i := range str {
			if str[i] == b[1] {
				str[i] = b[4]
			}
		}
		result, _ = strconv.Atoi(string(str))

	}

	if b == "[oct]" {
		result, _ = strconv.Atoi(strconv.FormatInt(int64(value), 8))
	}

	if b == "[bksp]" {
		str := strconv.Itoa(value)
		if len(str) <= 1 {
			result = 0
		} else {
			result, _ = strconv.Atoi(str[:len(str)-1])
		}
	}

	if result < 10000 {
		return result
	}

	return value
}

func format(s string) []string {
	return strings.Split(s, " ")
}

func part1(s string) int {
	buttons := format(s)
	list := map[int]bool{}
	for i := range buttons {
		for j := range buttons {
			for k := range buttons {
				value := 0
				value = press(value, buttons[i])
				value = press(value, buttons[j])
				value = press(value, buttons[k])
				list[value] = true
			}
		}
	}

	result := 0
	for key := range list {
		result += key
	}

	return result
}

func part2(s string) int {
	buttons := format(s)

	var stack deque.Deque[int]
	stack.PushBack(0)
	visited := [10000]bool{}
	visited[0] = true

	for stack.Len() > 0 {
		curr := stack.PopBack()
		for i := range buttons {
			next := press(curr, buttons[i])

			if visited[next] {
				continue
			}
			stack.PushBack(next)
			visited[next] = true
		}
	}

	result := 0

	for i := range visited {
		if visited[i] {
			result += i
		}
	}

	return result
}

func main() {
	content, err := os.ReadFile("../../../inputs/2026/day05/test.txt")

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

	content, err = os.ReadFile("../../../inputs/2026/day05/input.txt")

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
