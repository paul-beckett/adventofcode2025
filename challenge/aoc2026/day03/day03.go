package day03

import (
	"aoc2025/internal/math"
	"errors"
)

const corner = '#'

type Day03 struct {
	data []string
}

func NewDay03(data []string) *Day03 {
	return &Day03{data: data}
}

type square struct {
	topLeft     math.Vector2
	bottomRight math.Vector2
}

func squares(data []string) []square {
	var s []square
	for y1 := range len(data) - 1 {
		for x1 := range len(data[y1]) - 1 {
			if data[y1][x1] != corner {
				continue
			}

			for x2 := x1 + 1; x2 < len(data[y1]); x2++ {
				if data[y1][x2] != corner {
					continue
				}
				y2 := y1 + x2 - x1
				if y2 >= len(data) {
					break
				}
				if data[y2][x1] == corner && data[y2][x2] == corner {
					s = append(s, square{
						topLeft:     math.Vector2{X: x1, Y: y1},
						bottomRight: math.Vector2{X: x2, Y: y2},
					})
				}
			}
		}
	}
	return s
}

func (d *Day03) Part1() (int, error) {
	return len(squares(d.data)), nil
}

func (d *Day03) Part2() (int, error) {
	return 0, errors.ErrUnsupported
}
