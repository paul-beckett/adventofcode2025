package day02_test

import (
	"aoc2025/challenge/aoc2026/day02"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPart1(t *testing.T) {
	var testCases = map[string]struct {
		data string
		want int
	}{
		"obbvb": {
			data: `obbvb`,
			want: 16,
		},
		"roygbv": {
			data: `roygbv`,
			want: 11,
		},
		"vbgyor": {
			data: `vbgyor`,
			want: 30,
		},
		"vvvvvv": {
			data: `vvvvvv`,
			want: 35,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			//given
			day := day02.NewDay02(strings.Split(tc.data, "\n"))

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
		"rybryb": {
			data: `rybryb`,
			want: 32,
		},
		"vrvbvg": {
			data: `vrvbvg`,
			want: 33,
		},
		"groovyyoyo": {
			data: `groovyyoyo`,
			want: 55,
		},
		"roygbvroygbvroygbv": {
			data: `roygbvroygbvroygbv`,
			want: 103,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			//given
			day := day02.NewDay02(strings.Split(tc.data, "\n"))

			//when
			got, err := day.Part2()

			//then
			assert.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}
