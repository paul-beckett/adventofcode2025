package day09_test

import (
	"aoc2025/challenge/aoc2026/day09"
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
			data: `...#..
......
F...F.
L..7..
......
...#..`,
			want: 290521,
		},
		"example2": {
			data: `F-7
|#|
L-J`,
			want: 50104,
		},
		"example3": {
			data: `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`,
			want: 1853455,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			//given
			day := day09.NewDay09(strings.Split(tc.data, "\n"))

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
			data: `F-7#F7
L.....
F..JF.
L..7..
F.....
L-J#LJ`,
			want: 662985,
		},
		"example2": {
			data: `F-7
|#|
L-J`,
			want: 50104,
		},
		"example3": {
			data: `F7F-.....7
|||F..|L..
..||FJL-..
...LJF-..J
L..7#L..-7
F..JF-.F7|
|F7#L..|||
|||F...JLJ
||||..---7
LJLJL----J
`,
			want: 2663193,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			//given
			day := day09.NewDay09(strings.Split(tc.data, "\n"))

			//when
			got, err := day.Part2()

			//then
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
