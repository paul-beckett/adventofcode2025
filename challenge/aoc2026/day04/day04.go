package day04

import (
	"strings"
)

type Day04 struct {
	data []string
}

func NewDay04(data []string) *Day04 {
	return &Day04{data: data}
}

func (d *Day04) Part1() (int, error) {
	total := 0
	for _, line := range d.data {
		total += instructionCount(line)
	}
	return total, nil
}

func instructionCount(barcode string) int {
	for n := 1; n <= len(barcode); n++ {
		if hasPattern(barcode, n) {
			return n
		}
	}
	return -1
}

func hasPattern(barcode string, length int) bool {
	pattern := []rune(barcode[:length])
	for i := 0; i < len(barcode); i += length {
		chunk := []rune(barcode[i:min(i+length, len(barcode))])
		for j := range len(chunk) {
			if chunk[j] == pattern[j] || chunk[j] == '?' {
				continue
			}
			if pattern[j] == '?' {
				pattern[j] = chunk[j]
				continue
			}
			return false
		}
	}
	return true
}

func (d *Day04) Part2() (int, error) {
	barcode := strings.Join(d.data, "")
	return instructionCount(barcode), nil
}
