package day09

import "math/bits"

type cell uint8

var (
	allCells   = [7]cell{cellVertical, cellHorizontal, cellSE, cellSW, cellNE, cellNW}
	charToTile = map[rune]cell{
		'#': cellObstruction,
		'|': cellVertical,
		'-': cellHorizontal,
		'F': cellSE,
		'7': cellSW,
		'L': cellNE,
		'J': cellNW,
		'.': cellDamaged,
	}
	printTime = map[cell]int{
		cellVertical:   2,
		cellHorizontal: 3,
		cellSE:         5,
		cellSW:         7,
		cellNE:         11,
		cellNW:         13,
	}
)

const (
	cellObstruction cell = 1 << iota // #
	cellVertical                     // |
	cellHorizontal                   // -
	cellSE                           // F
	cellSW                           // 7
	cellNE                           // L
	cellNW                           // J

	cellAll     cell = (1 << 7) - 1 // 0b11111111 (all 8 valid)
	cellDamaged      = cellAll &^ cellObstruction
)

func (c cell) Count() int {
	return bits.OnesCount8(uint8(c))
}

func (c cell) IsResolved() bool {
	return bits.OnesCount8(uint8(c)) == 1
}

func (c cell) Has(conn cell) bool {
	return c&conn != 0
}

func (c cell) PrintTime() int {
	return printTime[c]
}

// Direction masks group every tile that connects in that direction
const (
	connectsUp    = cellVertical | cellNE | cellNW
	connectsDown  = cellVertical | cellSE | cellSW
	connectsLeft  = cellHorizontal | cellSW | cellNW
	connectsRight = cellHorizontal | cellSE | cellNE
)
