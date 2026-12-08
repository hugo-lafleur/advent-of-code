package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	z3 "github.com/Z3Prover/z3/src/api/go"
	"github.com/gammazero/deque"
)

type machine struct {
	diagram []bool
	buttons [][]int
	joltage []int
}

func format(s string) []machine {
	lines := strings.Split(s, "\n")
	result := []machine{}
	for _, line := range lines {
		diagram := []bool{}
		buttons := [][]int{}
		joltage := []int{}
		parts := strings.Split(line, " ")
		for i := range parts[0] {
			if parts[0][i] != '[' && parts[0][i] != ']' {
				if parts[0][i] == '#' {
					diagram = append(diagram, true)
				} else {
					diagram = append(diagram, false)
				}
			}
		}
		for i := 1; i < len(parts)-1; i++ {
			button := []int{}
			for _, str := range strings.FieldsFunc(parts[i], func(r rune) bool {
				return r == '(' || r == ')' || r == ','
			}) {
				n, _ := strconv.Atoi(str)
				button = append(button, n)
			}
			buttons = append(buttons, button)
		}
		for _, str := range strings.FieldsFunc(parts[len(parts)-1], func(r rune) bool {
			return r == ',' || r == '{' || r == '}'
		}) {
			n, _ := strconv.Atoi(str)
			joltage = append(joltage, n)
		}
		result = append(result, machine{diagram, buttons, joltage})
	}
	return result
}

type state struct {
	lights  int
	presses int
}

func fewestPressesLight(m machine) int {
	n := len(m.diagram)
	target := 0
	for i := range m.diagram {
		target <<= 1
		if m.diagram[i] {
			target++
		}
	}
	var dq deque.Deque[state]
	dq.PushBack(state{0, 0})
	visited := map[int]bool{}
	visited[0] = true
	for dq.Len() != 0 {
		curr := dq.PopFront()
		if curr.lights == target {
			return curr.presses
		}
		for _, b := range m.buttons {
			nextLights := curr.lights
			for _, i := range b {
				nextLights ^= (1 << (n - 1 - i))
			}
			if !visited[nextLights] {
				visited[nextLights] = true
				dq.PushBack(state{nextLights, curr.presses + 1})
			}
		}
	}
	return -1
}

func part1(s string) int {
	machines := format(s)
	result := 0
	for _, m := range machines {
		result += fewestPressesLight(m)
	}
	return result
}

func fewestPressesJoltage(m machine, ctx *z3.Context) int {
	n := len(m.joltage)
	s := ctx.NewSolver()
	vars := []*z3.Expr{}
	total := ctx.MkIntConst("total")
	for i := range m.buttons {
		vars = append(vars, ctx.MkIntConst(fmt.Sprintf("%d", i)))
		s.Assert(ctx.MkGe(vars[i], ctx.MkInt(0, ctx.MkIntSort())))
	}

	s.Assert(ctx.MkGe(total, ctx.MkInt(0, ctx.MkIntSort())))
	s.Assert(ctx.MkEq(total, ctx.MkAdd(vars...)))
	joltageVars := make([][]*z3.Expr, n)
	for i := range n {
		joltageVars[i] = []*z3.Expr{}
	}
	for i := range m.buttons {
		for _, j := range m.buttons[i] {
			joltageVars[j] = append(joltageVars[j], vars[i])
		}
	}
	for i := range m.joltage {
		sum := ctx.MkAdd(joltageVars[i]...)
		j := ctx.MkInt(m.joltage[i], ctx.MkIntSort())
		s.Assert(ctx.MkEq(sum, j))
	}
	result := -1
	for s.Check() == z3.Satisfiable {
		model := s.Model()
		val, _ := model.Eval(total, true)

		result, _ = strconv.Atoi(val.String())

		s.Assert(ctx.MkLt(total, ctx.MkInt(result, ctx.MkIntSort())))
	}
	return result
}

func part2(s string) int {
	machines := format(s)
	result := 0
	ctx := z3.NewContext()
	for _, m := range machines {
		result += fewestPressesJoltage(m, ctx)
	}
	return result
}

func main() {
	content, err := os.ReadFile("../../../inputs/2025/day10/test.txt")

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

	content, err = os.ReadFile("../../../inputs/2025/day10/input.txt")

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
