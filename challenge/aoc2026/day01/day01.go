package day01

import (
	"aoc2025/internal/must"
	"cmp"
	"slices"
)

type Day01 struct {
	data []int
}

func NewDay01(data []string) *Day01 {
	var ints []int
	for _, n := range data {
		ints = append(ints, must.ParseInt(n))
	}
	return &Day01{data: ints}
}

// Part1 frequency count, then sort highest first
func (d *Day01) Part1() (int, error) {
	descending := func(a, b int) int { return cmp.Compare(b, a) }
	return solve(d.data, descending), nil
}

func solve(data []int, compareF func(a, b int) int) int {
	counts := make(map[int]int)
	for _, n := range data {
		counts[n]++
	}

	type c struct {
		k, v int
	}
	var keys []c
	for k, v := range counts {
		keys = append(keys, c{k: k, v: v})
	}
	slices.SortFunc(keys, func(a, b c) int {
		return compareF(a.v, b.v)
	})

	total := 1
	for _, k := range keys[:3] {
		total *= k.k
	}
	return total
}

// Part2 frequency count, then sort lowest first
func (d *Day01) Part2() (int, error) {
	ascending := func(a, b int) int { return cmp.Compare(a, b) }
	return solve(d.data, ascending), nil
}
