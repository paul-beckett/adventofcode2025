package day11

import (
	"aoc2025/internal/must"
	"cmp"
	"math"
	"slices"
	"strings"
)

type Day11 struct {
	instructions []instr
}

type instr struct {
	op        string
	v         int
	hasCond   bool
	cond      string
	threshold int
}

func (i *instr) condition(n int) bool {
	if !i.hasCond {
		return true
	}
	if i.cond == "<" {
		return n < i.threshold
	}
	return n > i.threshold
}

func (i *instr) conditionRange(truth bool) intRange {
	if !i.hasCond {
		return intRange{low: math.MinInt, high: math.MaxInt}
	}
	if i.cond == "<" {
		if truth {
			return intRange{low: math.MinInt, high: i.threshold - 1}
		}
		return intRange{low: i.threshold, high: math.MaxInt}
	}

	if truth {
		return intRange{low: i.threshold + 1, high: math.MaxInt}
	}
	return intRange{low: math.MinInt, high: i.threshold}

}

func (i *instr) apply(n int) int {
	if i.op == "+" {
		return n + i.v
	}
	return i.v - n
}

func (i *instr) applyRange(r intRange) intRange {
	return r
}

func (i *instr) applyReverse(r intRange) []intRange {
	var intRanges []intRange
	truth := i.conditionRange(true)
	var reversed intRange
	switch i.op {
	case "+":
		reversed = intRange{low: r.low - i.v, high: r.high - i.v}
	case "-":
		reversed = intRange{low: i.v - r.high, high: i.v - r.low}
	}
	if v, ok := reversed.intersect(truth); ok {
		intRanges = append(intRanges, v)
	}

	if i.hasCond {
		falsey := i.conditionRange(false)
		if v, ok := falsey.intersect(r); ok {
			intRanges = append(intRanges, v)
		}
	}
	return intRanges
}

type intRange struct {
	low, high int
}

func (i *intRange) intersect(r intRange) (intRange, bool) {
	l := max(i.low, r.low)
	h := min(i.high, r.high)
	if l > h {
		return intRange{}, false
	}
	return intRange{low: l, high: h}, true
}

func mergeIntRanges(intRanges []intRange) []intRange {
	if len(intRanges) == 0 {
		return nil
	}
	slices.SortFunc(intRanges, func(a, b intRange) int {
		return cmp.Or(a.low-b.low, a.high-b.high)
	})

	merged := []intRange{intRanges[0]}
	for _, i := range intRanges[1:] {
		last := &merged[len(merged)-1]
		if last.high+1 >= i.low {
			last.low = min(last.low, i.low)
			last.high = max(last.high, i.high)
		} else {
			merged = append(merged, i)
		}
	}
	return merged
}

func parseInstr(s string) instr {
	fields := strings.Fields(s)
	var i instr
	switch op := fields[3]; op {
	case "+":
		i = instr{op: op, v: must.ParseInt(fields[4])}
	case "-":
		i = instr{op: op, v: must.ParseInt(fields[2])}
	}

	if len(fields) == 9 {
		i.hasCond = true
		i.cond = fields[7]
		i.threshold = must.ParseInt(fields[8])
	}
	return i
}

func NewDay11(data []string) *Day11 {
	var instructions []instr
	for _, line := range data {
		instructions = append(instructions, parseInstr(line))
	}

	return &Day11{instructions: instructions}
}

// Part1 simply walk through the instructions top to bottom
func (d *Day11) Part1() (int, error) {
	acc := 2026
	for _, c := range d.instructions {
		if c.condition(acc) {
			acc = c.apply(acc)
		}
	}
	return acc, nil
}

// Part2 walk through the instructions bottom to top. Splitting ranges on conditions. And merge them after each instruction.
func (d *Day11) Part2() (int, error) {
	target := 2026
	intRanges := []intRange{{low: target, high: target}}
	for _, i := range slices.Backward(d.instructions) {
		var next []intRange
		for _, r := range intRanges {
			next = append(next, i.applyReverse(r)...)
		}
		intRanges = mergeIntRanges(next)
	}
	count := 0
	for _, i := range intRanges {
		count += i.high - i.low + 1
	}

	return count, nil
}
