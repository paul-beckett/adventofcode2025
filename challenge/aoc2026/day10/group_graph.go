package day10

import (
	"aoc2025/internal/math"
	"fmt"
	"iter"
	"strings"

	"github.com/fzipp/astar"
)

type nodeID string

// robotGroup represents the robots positions in a region.
// Because go does not allow a slice to be treated as comparable then the key func produces a nodeID
type robotGroup []math.Vector2

func (r robotGroup) key() nodeID {
	var k strings.Builder
	for _, robot := range r {
		fmt.Fprintf(&k, "x=%d,y=%d", robot.X, robot.Y)
	}
	return nodeID(k.String())
}

type robotGroupGraph struct {
	Grid   vectorSet
	States map[nodeID]robotGroup
	Costs  map[math.Vector2]int
}

func (r *robotGroupGraph) Neighbours(id nodeID) iter.Seq[nodeID] {
	return func(yield func(nodeID) bool) {
		robots := r.States[id]
		for _, dir := range directions {
			var next robotGroup
			for _, n := range robots {
				pos := dir.Add(n)
				if r.Grid[pos] {
					next = append(next, pos)
				} else {
					next = append(next, n)
				}
			}
			nextID := next.key()
			r.States[nextID] = next
			if !yield(nextID) {
				return
			}
		}
	}
}

// heuristic provides a permissible a-star heuristic by using the dist the furthest away robot is from goal
func (r *robotGroupGraph) heuristic(curr, _ nodeID) float64 {
	group := r.States[curr]
	maxDist := 0
	for _, robot := range group {
		maxDist = max(maxDist, r.Costs[robot])
	}
	return float64(maxDist)
}

// cost returns a static amount. The dist from a nodeID state to its neighbour nodeID state is always 1.
func (r *robotGroupGraph) cost(_, _ nodeID) float64 {
	return 1
}

func (r *robotGroupGraph) findPath(start, goal nodeID) []nodeID {
	return astar.FindPath(r, start, goal, r.cost, r.heuristic)
}
