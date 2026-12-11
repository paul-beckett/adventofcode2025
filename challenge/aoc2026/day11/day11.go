package day11

import (
	"aoc2025/internal/must"
	"errors"
	"strings"
)

type Day11 struct {
	instructions []instruction
}

type instruction func(int) int

func add(n int) instruction {
	return func(acc int) int {
		return n + acc
	}
}

func sub(n int) instruction {
	return func(acc int) int {
		return n - acc
	}
}

func gtThan(n int, instr instruction) instruction {
	return func(acc int) int {
		if acc > n {
			return instr(acc)
		}
		return acc
	}
}

func lessThan(n int, instr instruction) instruction {
	return func(acc int) int {
		if acc < n {
			return instr(acc)
		}
		return acc
	}
}

func NewDay11(data []string) *Day11 {
	var instructions []instruction
	for _, line := range data {
		var instr instruction
		fields := strings.Fields(line)
		switch fields[3] {
		case "+":
			instr = add(must.ParseInt(fields[4]))
		case "-":
			instr = sub(must.ParseInt(fields[2]))
		}

		if len(fields) == 9 {
			switch fields[7] {
			case "<":
				instr = lessThan(must.ParseInt(fields[8]), instr)
			case ">":
				instr = gtThan(must.ParseInt(fields[8]), instr)
			}
		}

		instructions = append(instructions, instr)
	}

	return &Day11{instructions: instructions}
}

func (d *Day11) Part1() (int, error) {
	acc := 2026
	for _, instr := range d.instructions {
		acc = instr(acc)
	}
	return acc, nil
}

func (d *Day11) Part2() (int, error) {
	return 0, errors.ErrUnsupported
}
