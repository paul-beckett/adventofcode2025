package day03_test

import (
	"aoc2025/challenge/aoc2026/day03"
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
			data: `#...#
.....
.....
.....
#...#`,
			want: 1,
		},
		"example2": {
			data: `.#..#
.....
.....
.#..#
.....`,
			want: 1,
		},
		"example3": {
			data: `.....
.....
.##..
.##..
.....`,
			want: 1,
		},
		"example4": {
			data: `#.###
.##.#
##.##
.#.#.
.##.#`,
			want: 1,
		},

		"example5": {
			data: `#..#
.##.
.##.
#..#`,
			want: 2,
		},
		"example6": {
			data: `#...#
.....
..#.#
.....
#.#.#`,
			want: 2,
		},
		"example7": {
			data: `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`,
			want: 2,
		},
		"example8": {
			data: `.##..
.##.#
.....
#.##.
..##.`,
			want: 2,
		},
		"example9": {
			data: `#.#.#
.....
#.#.#
.....
#.#.#`,
			want: 5,
		},
		"example10": {
			data: `#####
#####
#####
#####
#####`,
			want: 30,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			//given
			day := day03.NewDay03(strings.Split(tc.data, "\n"))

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
		want int
	}{
		"example1": {
			data: `#...#
.....
.....
.....
#...#`,
			want: 1,
		},
		"example2": {
			data: `.#...
....#
.....
#....
...#.`,
			want: 1,
		},
		"example3": {
			data: `..#..
.....
#...#
.....
..#..`,
			want: 1,
		},
		"example4": {
			data: `....#..
.......
#......
.......
......#
.......
..#....`,
			want: 1,
		},
		"example5": {
			data: `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
			want: 6,
		},
		"example6": {
			data: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
			want: 6,
		},
		"example7": {
			data: `#.###
.##.#
##.##
.#.#.
.##.#`,
			want: 5,
		},
		"example8": {
			data: `#######
#######
#######
#######
#######
#######
#######`,
			want: 196,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			//given
			day := day03.NewDay03(strings.Split(tc.data, "\n"))

			//when
			got, err := day.Part2()

			//then
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
