package day06

import (
	"aoc2025/internal/math"
	"aoc2025/internal/must"
	"errors"
	"fmt"
	math2 "math"
	"strings"
	"unicode"
)

type Day06 struct {
	graph map[int]intSet
}

type intSet = map[int]bool

func NewDay06(data []string) *Day06 {
	return &Day06{graph: parseGraph(data)}
}

// parseGraph creates a map of ids to a set of all ids they are connected to
func parseGraph(data []string) map[int]intSet {
	graph := make(map[int]intSet)
	for _, line := range data {
		var nums []int
		for _, num := range strings.FieldsFunc(line, func(r rune) bool {
			return !unicode.IsNumber(r)
		}) {
			nums = append(nums, must.ParseInt(num))
		}
		id := nums[0]
		graph[id] = make(intSet)
		for _, n := range nums[1:] {
			graph[id][n] = true
		}
	}
	for id, others := range graph {
		for otherId := range others {
			if _, exists := graph[otherId]; !exists {
				graph[otherId] = make(intSet)
			}
			graph[otherId][id] = true
		}
	}
	return graph
}

// Part1 finds the corners and then calculates distance from each corner to every other point.
// The centre is the only point with the same distance from all 4 corners
func (d *Day06) Part1() (int, error) {
	var corners []int
	for id, neighbours := range d.graph {
		if len(neighbours) == 2 {
			corners = append(corners, id)
		}
	}

	candidates := bfs(d.graph, corners[0])
	for _, corner := range corners[1:] {
		bfs := bfs(d.graph, corner)
		for c, dst := range candidates {
			if bfs[c] != dst {
				delete(candidates, c)
			}
		}
	}
	if len(candidates) != 1 {
		return -1, errors.New("failed to find centre")
	}
	for id := range candidates {
		return id, nil
	}

	return -1, errors.ErrUnsupported
}

// Part2 attempts to triangulate from the known coords using the distances from them
// If it can't triangulate the target point then it fans out from the known points to find the next point that can be triangulated.
// Repeat until the target can be triangulated
func (d *Day06) Part2() (string, error) {
	return d.Part2WithCoords(2026, map[int]math.Vector2{
		1: {X: 47, Y: 30},
		2: {X: 29, Y: 59},
		3: {X: 56, Y: 35},
	})
}

func (d *Day06) Part2WithCoords(target int, coords map[int]math.Vector2) (string, error) {
	posByID := make(map[int]math.Vector2)
	dstByID := make(map[int]map[int]int)
	candidatesByID := make(map[int][]math.Vector2)
	for id, v := range coords {
		posByID[id] = v
		dstByID[id] = bfs(d.graph, id)
	}

	for {
		findCandidates(target, posByID, dstByID, candidatesByID)
		if len(candidatesByID[target]) == 1 {
			pos := candidatesByID[target][0]
			return fmt.Sprintf("%d,%d", pos.X, pos.Y), nil
		}
		if !findNextKnown(d.graph, posByID, dstByID, candidatesByID) {
			break
		}
	}
	return "", fmt.Errorf("failed to find target")
}

func bfs(graph map[int]intSet, start int) map[int]int {
	distances := make(map[int]int)

	visited := map[int]bool{start: true}
	queue := []int{start}
	level := 1
	for len(queue) > 0 {
		var next []int
		for _, id := range queue {
			for n := range graph[id] {
				if !visited[n] {
					visited[n] = true
					distances[n] = level
					next = append(next, n)
				}
			}
		}
		level++
		queue = next
	}
	return distances
}

func findCandidates(target int, posByID map[int]math.Vector2, dstByID map[int]map[int]int, candidatesByID map[int][]math.Vector2) {
	//fmt.Println("findCandidates", target)
	matches := func(pos math.Vector2) bool {
		for id, p := range posByID {
			dst := dstByID[id][target]
			manhattan := math2.Abs(float64(pos.X-p.X)) + math2.Abs(float64(pos.Y-p.Y))
			if int(manhattan) != dst {
				return false
			}
		}
		return true
	}

	if len(candidatesByID[target]) > 0 {
		//use known candidates if we have them
		var candidates []math.Vector2
		for _, c := range candidatesByID[target] {
			if matches(c) {
				candidates = append(candidates, c)
			}
		}
		candidatesByID[target] = candidates
		return
	}

	smallestDst := math2.MaxInt
	var closest math.Vector2
	for known, pos := range posByID {
		dst := dstByID[known][target]
		if dst < smallestDst {
			smallestDst = dst
			closest = pos
		}
	}

	var candidates []math.Vector2
	for i := range smallestDst {
		positions := []math.Vector2{
			{X: closest.X + i, Y: closest.Y + smallestDst - i},
			{X: closest.X + smallestDst - i, Y: closest.Y - i},
			{X: closest.X - i, Y: closest.Y - smallestDst + i},
			{X: closest.X - smallestDst + i, Y: closest.Y + i},
		}
		for _, pos := range positions {
			if matches(pos) {
				candidates = append(candidates, pos)
			}
		}
	}
	candidatesByID[target] = candidates
}

func findNextKnown(graph map[int]intSet, posByID map[int]math.Vector2, dstByID map[int]map[int]int, candidatesByID map[int][]math.Vector2) bool {
	visited := make(intSet)
	var queue []int
	for id := range posByID {
		visited[id] = true
		queue = append(queue, id)
	}
	for len(queue) > 0 {
		var next []int
		for _, id := range queue {
			if _, exists := posByID[id]; !exists {
				findCandidates(id, posByID, dstByID, candidatesByID)
				if len(candidatesByID[id]) == 1 {
					posByID[id] = candidatesByID[id][0]
					dstByID[id] = bfs(graph, id)
					return true
				}
			}
			for n := range graph[id] {
				if !visited[n] {
					visited[n] = true
					next = append(next, n)
				}
			}
		}
		queue = next
	}
	return false
}
