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

func (g grid) findResolved() (int, int, bool) {
	for y := range g {
		for x, c := range g[y] {
			if c.IsResolved() {
				return x, y, true
			}
		}
	}
	return -1, -1, false
}

// solve finds each unresolved trace in turn and tries traces in turn.
// The trace is checked for validity to ensure the trace is possible with neighbour traces (including only partially solved).
// If the trace joins 2 resolved traces, and it's not the last trace to be resolved, then walks the path to check it does not create a loop.
func (g grid) solve() bool {
	x, y, found := g.findUnresolved()
	if !found {
		return true
	}
	c := g.cellAt(x, y)
	for _, opt := range allCells {
		if c.Has(opt) {
			g[y][x] = opt
			if g.cellValid(opt, x, y) && g.solve() {
				return true
			}
			g[y][x] = c
		}
	}

	return false
}

func (g grid) cellValid(c cell, x, y int) bool {
	for _, check := range connChecks {
		other := g.cellAt(x+check.dir.X, y+check.dir.Y)
		if other.IsResolved() && c.Has(check.curr) != other.Has(check.next) {
			return false
		}
	}
	for _, n := range c.Connects() {
		if !g.cellAt(x+n.X, y+n.Y).IsResolved() {
			return true
		}
	}
	_, _, found := g.findUnresolved()

	return !found || !g.hasLoop(c, math.Vector2{X: x, Y: y})
}

func (g grid) hasLoop(c cell, start math.Vector2) bool {
	next := func(from math.Vector2, to math.Vector2) math.Vector2 {
		c := g.cellAt(to.X, to.Y)
		for _, n := range c.Connects() {
			neighbour := to.Add(n)
			if neighbour != from {
				return neighbour
			}
		}
		panic("not found")
	}

	type segment struct {
		prev math.Vector2
		curr math.Vector2
	}
	visited := map[math.Vector2]bool{start: true}
	var queue []segment
	for _, v := range c.Connects() {
		queue = append(queue, segment{prev: start, curr: start.Add(v)})
	}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if !g.cellAt(curr.curr.X, curr.curr.Y).IsResolved() {
			return false
		}
		n := next(curr.prev, curr.curr)
		if visited[n] {
			return true
		}
		visited[n] = true
		queue = append(queue, segment{prev: curr.curr, curr: n})
	}
	return false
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
