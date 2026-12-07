package day06_test

import (
	"aoc2025/challenge/aoc2026/day06"
	"aoc2025/internal/math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	var testCases = map[string]struct {
		data string
		want int
	}{
		"example1": {
			data: `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`,
			want: 6,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			//given
			day := day06.NewDay06(strings.Split(tc.data, "\n"))

			//when
			got, err := day.Part1()

			//then
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestPart2(t *testing.T) {
	var testCases = map[string]struct {
		data string
		want string
	}{
		"example1": {
			data: `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`,
			want: "12,22",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			//given
			day := day06.NewDay06(strings.Split(tc.data, "\n"))

			//when
			got, err := day.Part2WithCoords(7, map[int]math.Vector2{
				1: {X: 11, Y: 20},
				2: {X: 10, Y: 22},
				3: {X: 12, Y: 20},
			})

			//then
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
