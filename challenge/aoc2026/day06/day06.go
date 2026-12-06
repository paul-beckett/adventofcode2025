package day06

import (
	"aoc2025/internal/must"
	"errors"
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

func (d *Day06) Part1() (int, error) {
	var corner int
	for id, others := range d.graph {
		if len(others) != 2 {
			continue
		}
		corner = id
		break
	}

	var line []int
	visited := make(intSet)
	current := corner
	for {
		var targets []int
		visited[current] = true
		line = append(line, current)
		for id := range d.graph[current] {
			if !visited[id] {
				visited[id] = true
				targets = append(targets, id)
			}
		}
		if len(targets) == 0 {
			break
		}
		for target := range d.graph[targets[0]] {
			if !visited[target] && d.graph[targets[1]][target] {
				current = target
			}
		}
	}
	middle := len(line) / 2
	return line[middle], nil
}

func (d *Day06) Part2() (int, error) {
	return 0, errors.ErrUnsupported
}
