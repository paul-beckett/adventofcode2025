package day09

import "aoc2025/internal/math"

type grid [][]cell

func (g grid) cellAt(x, y int) cell {
	if y < 0 || y >= len(g) || x < 0 || x >= len(g[y]) {
		return cellObstruction
	}
	return g[y][x]
}

func (g grid) printTime() int {
	total := 0
	for y, line := range g {
		for x, c := range line {
			if !c.IsResolved() {
				continue
			}
			cost := c.PrintTime()
			factor := 1 + (x * 1000) + y
			total += cost * factor
		}
	}
	return total
}

func (g grid) resolveKnown() {
	for {
		change := false
		for y := range g {
			for x := 0; x < len(g[y]); x++ {
				c := g[y][x]
				if c.IsResolved() {
					continue
				}
				next := c
				for _, check := range connChecks {
					if !c.Has(check.curr) {
						continue
					}
					other := g.cellAt(x+check.dir.X, y+check.dir.Y)
					if !other.Has(check.next) {
						next &^= check.curr
					} else if other.IsResolved() {
						next &= check.curr
					}
				}
				if c != next {
					change = true
					g[y][x] = next
				}
			}
		}
		if change == false {
			break
		}
	}
}

func (g grid) findUnresolved() (int, int, bool) {
	for y := range g {
		for x, c := range g[y] {
			if !c.IsResolved() {
				return x, y, true
			}
		}
	}
	return -1, -1, false
}

func (g grid) solve() bool {
	x, y, found := g.findUnresolved()
	if !found {
		return true
	}
	c := g.cellAt(x, y)
	for _, opt := range allCells {
		if c.Has(opt) && g.isValid(opt, x, y) {
			g[y][x] = opt
			if g.solve() {
				return true
			}
			g[y][x] = c
		}
	}

	return false
}

func (g grid) isValid(c cell, x, y int) bool {
	for _, check := range connChecks {
		other := g.cellAt(x+check.dir.X, y+check.dir.Y)
		if c.Has(check.curr) != other.Has(check.next) {
			return false
		}
	}
	return true
}

type connCheck struct {
	dir  math.Vector2
	curr cell
	next cell
}

var connChecks = []connCheck{
	{dir: math.Vector2{X: 0, Y: -1}, curr: connectsUp, next: connectsDown},
	{dir: math.Vector2{X: 1, Y: 0}, curr: connectsRight, next: connectsLeft},
	{dir: math.Vector2{X: 0, Y: 1}, curr: connectsDown, next: connectsUp},
	{dir: math.Vector2{X: -1, Y: 0}, curr: connectsLeft, next: connectsRight},
}
