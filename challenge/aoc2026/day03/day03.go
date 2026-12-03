package day03

import (
	"aoc2025/internal/math"
)

const corner = '#'

type Day03 struct {
	corners map[math.Vector2]bool
}

func NewDay03(data []string) *Day03 {
	corners := make(map[math.Vector2]bool)
	for y, line := range data {
		for x, c := range line {
			if c == corner {
				corners[math.Vector2{X: x, Y: y}] = true
			}
		}
	}
	return &Day03{corners: corners}
}

// countSquares counts the number of times co-ords p,q,r, and s form a square
func countSquares(corners map[math.Vector2]bool, selector func(p, q math.Vector2) bool) int {
	count := 0
	for p := range corners {
		for q := range corners {
			if !selector(p, q) {
				continue
			}
			dx := q.X - p.X
			dy := q.Y - p.Y
			r := math.Vector2{X: p.X - dy, Y: p.Y + dx}
			s := math.Vector2{X: q.X - dy, Y: q.Y + dx}
			if corners[r] && corners[s] {
				count++
			}
		}
	}
	return count
}

func (d *Day03) Part1() (int, error) {
	sameRow := func(p, q math.Vector2) bool {
		return p.X < q.X && p.Y == q.Y
	}

	return countSquares(d.corners, sameRow), nil
}

func (d *Day03) Part2() (int, error) {
	offset := func(p, q math.Vector2) bool {
		return p.X < q.X && p.Y <= q.Y
	}
	return countSquares(d.corners, offset), nil
}
