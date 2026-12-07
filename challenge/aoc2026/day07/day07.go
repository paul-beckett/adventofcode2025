package day07

import (
	"aoc2025/internal/math"
	"aoc2025/internal/must"
	"errors"
	"fmt"
	"strings"
)

type Day07 struct {
	instructions map[string]string
}

func NewDay07(data []string) *Day07 {
	instructions := make(map[string]string)
	for _, d := range data {
		node, instr, found := strings.Cut(d, " ")
		if !found {
			panic(fmt.Sprintf("invalid instruction:%s", d))
		}
		instructions[node] = instr
	}
	return &Day07{instructions: instructions}
}

func (d *Day07) Part1() (string, error) {
	pos := resolve("SHOVEL", make(map[string]math.Vector2), d.instructions)
	return fmt.Sprintf("%d,%d", pos.X, pos.Y), nil
}

// resolve recursively walks the graph and adds found positions to the cache
func resolve(node string, cache map[string]math.Vector2, instructions map[string]string) math.Vector2 {
	if v, ok := cache[node]; ok {
		return v
	}
	var pos math.Vector2
	instr := strings.Fields(instructions[node])
	switch {
	case instr[1] == "at":
		pos = asVector2(instr[2])
	case instr[1] == "between":
		a, b := resolve(instr[2], cache, instructions), resolve(instr[4], cache, instructions)
		pos = math.Vector2{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}
	default:
		a := resolve(instr[3], cache, instructions)
		offset := asVector2(instr[1])
		pos = a.Add(offset)
	}
	cache[node] = pos
	return pos
}

func asVector2(pos string) math.Vector2 {
	coords := strings.Split(pos, ",")
	return math.Vector2{X: must.ParseInt(coords[0]), Y: must.ParseInt(coords[1])}
}

// Part2 finds the position of the X location
// TODO there may be multiple bits of info for the same location. Will need to solve and rearrange simultaneous equations
func (d *Day07) Part2() (string, error) {
	return "not implemented", errors.ErrUnsupported
	pos := resolve("X", make(map[string]math.Vector2), d.instructions)
	return fmt.Sprintf("%d,%d", pos.X, pos.Y), nil
}
