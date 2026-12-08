package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	z3 "github.com/Z3Prover/z3/src/api/go"
)

func format(s string) [][]string {
	lines := strings.Split(s, "\n")
	result := make([][]string, len(lines))
	for i, line := range lines {
		split := strings.Fields(line)

		if len(split) == 0 {
			continue
		}

		result[i] = split
	}
	return result
}

func solve(s string, goal string) string {
	instructions := format(s)

	ctx := z3.NewContext()
	solver := ctx.NewSolver()

	list := map[string]bool{}

	for _, instruction := range instructions {
		key := instruction[0]
		list[key] = true
		if instruction[2] == "at" {
			continue
		} else if instruction[2] == "between" {
			list[instruction[3]] = true
			list[instruction[5]] = true
		} else if instruction[3] == "from" {
			list[instruction[4]] = true
		}
	}

	vars := map[string]*z3.Expr{}

	for key := range list {
		vars[key+"x"] = ctx.MkRealConst(key + "x")
		vars[key+"y"] = ctx.MkRealConst(key + "y")
	}

	for _, instr := range instructions {
		key := instr[0]
		if instr[2] == "at" {
			coords := strings.Split(instr[3], ",")
			x, _ := strconv.Atoi(coords[0])
			y, _ := strconv.Atoi(coords[1])
			solver.Assert(ctx.MkEq(vars[key+"x"], ctx.MkReal(x, 1)))
			solver.Assert(ctx.MkEq(vars[key+"y"], ctx.MkReal(y, 1)))
		} else if instr[2] == "between" {
			A, B := instr[3], instr[5]
			solver.Assert(ctx.MkEq(ctx.MkMul(vars[key+"x"], ctx.MkReal(2, 1)), ctx.MkAdd(vars[A+"x"], vars[B+"x"])))
			solver.Assert(ctx.MkEq(ctx.MkMul(vars[key+"y"], ctx.MkReal(2, 1)), ctx.MkAdd(vars[A+"y"], vars[B+"y"])))
		} else if instr[3] == "from" {
			coords := strings.Split(instr[2], ",")
			dx, _ := strconv.Atoi(coords[0])
			dy, _ := strconv.Atoi(coords[1])
			A := instr[4]
			solver.Assert(ctx.MkEq(vars[key+"x"], ctx.MkAdd(vars[A+"x"], ctx.MkReal(dx, 1))))
			solver.Assert(ctx.MkEq(vars[key+"y"], ctx.MkAdd(vars[A+"y"], ctx.MkReal(dy, 1))))
		}
	}

	x, y := "", ""

	if solver.Check() == z3.Satisfiable {
		model := solver.Model()
		X, _ := model.Eval(vars[goal+"x"], true)
		x = X.String()
		Y, _ := model.Eval(vars[goal+"y"], true)
		y = Y.String()

	}

	nx, _ := strconv.Atoi(x[:len(x)-2])
	ny, _ := strconv.Atoi(y[:len(y)-2])

	return fmt.Sprintf("%d,%d", nx, ny)
}

func part1(s string) string {
	return solve(s, "SHOVEL")
}

func part2(s string) string {
	return solve(s, "X")
}

func main() {
	content, err := os.ReadFile("../../../inputs/2026/day07/test.txt")

	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Test :\n")
	start := time.Now()
	fmt.Printf("\nPart 1 : %v\n", part1(string(content)))
	fmt.Println(time.Since(start))

	content, err = os.ReadFile("../../../inputs/2026/day07/input.txt")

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
