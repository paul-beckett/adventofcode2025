package day10

import (
	"aoc2025/internal/math"
	"maps"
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

// Part1 is a simple bfs for each robot to reach its goal
func (d *Day10) Part1() (int, error) {
	total := 1
	for _, r := range d.regions {
		steps := 0
		costs, _ := d.costsFromGoals(r)
		for robot := range r.robots {
			steps += costs[robot]
		}
		total *= steps
	}
	return total, nil
}

type robotPair struct {
	robot math.Vector2
	goal  math.Vector2
}

// costsFromGoals expands a bfs from each goal, storing the cost to each reachable node
// It also pairs the robot with its goal
func (d *Day10) costsFromGoals(r region) (map[math.Vector2]int, []robotPair) {
	costs := make(map[math.Vector2]int)
	var pairs []robotPair
	for goal := range r.shelters {
		goalCosts, robot := d.costsFromGoal(r, goal)
		maps.Copy(costs, goalCosts)
		pairs = append(pairs, robotPair{
			robot: robot,
			goal:  goal,
		})
	}
	return costs, pairs
}

func (d *Day10) costsFromGoal(r region, goal math.Vector2) (map[math.Vector2]int, math.Vector2) {
	dist := 0
	queue := []math.Vector2{goal}
	visited := vectorSet{goal: true}
	costs := make(map[math.Vector2]int)
	var robot math.Vector2
	for len(queue) > 0 {
		var next []math.Vector2
		for _, v := range queue {
			costs[v] = dist
			if r.robots[v] {
				robot = v
			}
			for _, dir := range directions {
				pos := v.Add(dir)
				if r.grid[pos] && !visited[pos] {
					visited[pos] = true
					next = append(next, pos)
				}
			}
		}
		dist++
		queue = next
	}
	return costs, robot
}

// Part2 uses an a-star search that treats each regions robots as a single robotGroup
func (d *Day10) Part2() (int, error) {
	total := 1
	for _, r := range d.regions {
		total *= d.solveRegion(r)
	}
	return total, nil
}

func (d *Day10) solveRegion(r region) int {
	states := make(map[nodeID]robotGroup)
	costs, pairs := d.costsFromGoals(r)
	var robots robotGroup
	var shelters robotGroup
	for _, pair := range pairs {
		robots = append(robots, pair.robot)
		shelters = append(shelters, pair.goal)
	}
	start := robots.key()
	goal := shelters.key()
	states[start] = robots
	states[goal] = shelters

	graph := robotGroupGraph{
		Grid:   r.grid,
		States: states,
		Costs:  costs,
	}
	path := graph.findPath(start, goal)
	return len(path) - 1
}
