package day08

import (
	"aoc2025/internal/must"
	"math"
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
	return solve(d.start, d.length, d.seed)
}

func (d *Day08) Part2() (string, error) {
	return solve(d.start+100_000_000_000_000, d.length, d.seed)
}

// solve discovered this was about triangle numbers but needed some help to work out how to write the formula
func solve(start, length int, seed string) (string, error) {
	var password strings.Builder
	for i := start; i < start+length; i++ {
		j := i
		for j > len(seed) {
			n := int(math.Round(math.Sqrt(2 * float64(j-len(seed)))))
			j = (n*(n+3))/2 - j + len(seed)
		}
		password.WriteString(string(seed[j-1]))
	}

	return password.String(), nil
}
