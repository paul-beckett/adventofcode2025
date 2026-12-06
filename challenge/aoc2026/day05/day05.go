package day05

import (
	"aoc2025/internal/must"
	"strconv"
	"strings"
)

type Day05 struct {
	instructions []instr
}

type instr func(int) int

func appendA(a int) instr {
	return func(n int) int {
		return n*10 + a
	}
}

func multiplyA(a int) instr {
	return func(n int) int {
		return n * a
	}
}

func divideA(a int) instr {
	return func(n int) int {
		return n / a
	}
}

func replaceAB(a int, b int) instr {
	return func(n int) int {
		s := strings.ReplaceAll(strconv.Itoa(n), strconv.Itoa(a), strconv.Itoa(b))
		return must.ParseInt(s)
	}
}

func oct() instr {
	return func(n int) int {
		return must.ParseInt(strconv.FormatInt(int64(n), 8))
	}
}

func bksp() instr {
	return divideA(10)
}

func NewDay05(data []string) *Day05 {
	s := strings.ReplaceAll(data[0], "[", "")
	s = strings.ReplaceAll(s, "]", "")

	var instructions []instr
	for _, f := range strings.Fields(s) {
		var i instr
		switch {
		case f == "bksp":
			i = bksp()
		case f == "oct":
			i = oct()
		case f[0] == '*':
			i = multiplyA(must.ParseInt(f[1:]))
		case f[0] == '/':
			i = divideA(must.ParseInt(f[1:]))
		case strings.Contains(f, "->"):
			i = replaceAB(must.ParseInt(f[0:1]), must.ParseInt(f[len(f)-1:]))
		default:
			i = appendA(must.ParseInt(f))
		}
		instructions = append(instructions, i)
	}
	return &Day05{instructions: instructions}
}

// Part1 is a BFS with max distance of 3
func (d *Day05) Part1() (int, error) {
	queue := []int{0}
	visited := make(map[int]bool)
	visited[0] = true
	for range 3 {
		queue = applyRound(visited, queue, d.instructions)
	}

	return sum(visited), nil
}

// Part2 is a BFS that keeps going until no new numbers left (<=9999)
func (d *Day05) Part2() (int, error) {
	queue := []int{0}
	visited := make(map[int]bool)
	visited[0] = true
	for len(queue) > 0 {
		queue = applyRound(visited, queue, d.instructions)
	}
	return sum(visited), nil
}

func applyRound(visited map[int]bool, nums []int, instructions []instr) []int {
	var next []int
	for _, n := range nums {
		for _, i := range instructions {
			num := i(n)
			if num > 9999 || visited[num] {
				continue
			}
			visited[num] = true
			next = append(next, num)
		}
	}
	return next
}

func sum(m map[int]bool) int {
	total := 0
	for n := range m {
		total += n
	}
	return total
}
