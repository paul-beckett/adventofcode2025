package day10

import (
	"aoc2025/internal/math"
	"errors"
	"unicode"
)

type vectorSet map[math.Vector2]bool

type region struct {
	grid     vectorSet
	robots   vectorSet
	shelters vectorSet
}

func newRegion() region {
	return region{
		grid:     make(vectorSet),
		robots:   make(vectorSet),
		shelters: make(vectorSet),
	}
}

type Day10 struct {
	regions []region
}

func NewDay10(data []string) *Day10 {
	var regions []region
	current := newRegion()

	for y, row := range data {
		if row == "" {
			regions = append(regions, current)
			current = newRegion()
		}
		for x, c := range row {
			if c == '#' || unicode.IsSpace(c) {
				continue
			}
			v := math.Vector2{X: x, Y: y}
			current.grid[v] = true
			switch c {
			case '@':
				current.robots[v] = true
			case 'S':
				current.shelters[v] = true
			}
		}
	}
	regions = append(regions, current)
	return &Day10{regions: regions}
}

var directions = []math.Vector2{
	{0, -1}, {1, 0}, {0, 1}, {-1, 0},
}

func (d *Day10) Part1() (int, error) {
	total := 1
	for _, r := range d.regions {
		count := 0
		for robot := range r.robots {
			count += d.countStepsToNearestShelter(robot, r)
		}
		total *= count
	}
	return total, nil
}

func (d *Day10) countStepsToNearestShelter(robot math.Vector2, region region) int {
	count := 0
	queue := []math.Vector2{robot}
	visited := map[math.Vector2]bool{robot: true}
	for len(queue) > 0 {
		var next []math.Vector2
		for _, v := range queue {
			if region.shelters[v] {
				return count
			}
			for _, dir := range directions {
				pos := v.Add(dir)
				if region.grid[pos] && !visited[pos] {
					visited[pos] = true
					next = append(next, pos)
				}
			}
		}
		count++
		queue = next
	}
	return count
}

func (d *Day10) Part2() (int, error) {
	return 0, errors.ErrUnsupported
}
