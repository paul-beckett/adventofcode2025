package day02

type Day02 struct {
	path []rune
}

func NewDay02(data []string) *Day02 {
	return &Day02{path: []rune(data[0])}
}

type node struct {
	v    rune
	next *node
}

func from(s string) *node {
	head := &node{
		v: rune(s[0]),
	}
	tail := head
	for _, ch := range s[1:] {
		curr := &node{v: ch}
		tail.next = curr
		tail = curr
	}
	tail.next = head
	return head
}

// Part1 simple linked list iteration counting the steps
func (d *Day02) Part1() (int, error) {
	return solve(from(`roygbv`), d.path), nil
}

func solve(waypoint *node, program []rune) int {
	steps := 0
	curr := waypoint
	for _, ch := range program {
		for {
			curr = curr.next
			steps++
			if curr.v == ch {
				break
			}
		}
	}
	return steps
}

// Part2 group the original path by its waypoint, select `r` then all other waypoints in reverse order. And then the same linked list as part1
func (d *Day02) Part2() (int, error) {
	waypoints := `roygbv`

	byR := make(map[rune][]rune)
	for _, ch := range d.path {
		byR[ch] = append(byR[ch], ch)
	}
	var path []rune
	path = append(path, byR[rune(waypoints[0])]...)
	for i := len(waypoints) - 1; i >= 1; i-- {
		path = append(path, byR[rune(waypoints[i])]...)
	}
	return solve(from(waypoints), path), nil
}
