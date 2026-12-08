package day08

import (
	"aoc2025/internal/must"
	"errors"
	"slices"
	"strings"
)

type Day08 struct {
	seed   string
	start  int
	length int
}

func NewDay08(data []string) *Day08 {
	return &Day08{
		seed:   strings.TrimPrefix(data[0], "Seed: "),
		start:  must.ParseInt(strings.TrimPrefix(data[1], "Password start: ")),
		length: must.ParseInt(strings.TrimPrefix(data[2], "Password length: ")),
	}
}

func (d *Day08) Part1() (string, error) {
	i := 1
	seed := d.seed
	for len(seed) <= d.start+d.length {
		step := []rune(seed[i-1 : i+i-1])
		slices.Reverse(step)
		seed = seed + string(step)
		i++
	}
	return seed[d.start-1 : d.start-1+d.length], nil
}

func (d *Day08) Part2() (int, error) {
	return 0, errors.ErrUnsupported
}
