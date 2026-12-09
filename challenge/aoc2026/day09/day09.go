package day09

type Day09 struct {
	cells grid
}

func NewDay09(data []string) *Day09 {
	grid := make(grid, len(data))
	for i, line := range data {
		grid[i] = make([]cell, len(line))
		for j, ch := range line {
			grid[i][j] = charToTile[ch]
		}
	}
	return &Day09{cells: grid}
}

func (d *Day09) Part1() (int, error) {
	d.cells.resolveKnown()
	return d.cells.printTime(), nil
}

func (d *Day09) Part2() (int, error) {
	d.cells.resolveKnown()
	//d.cells.solve()
	return d.cells.printTime(), nil
}
