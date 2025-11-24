package board

type Board struct {
	Cells [][]rune
}

func NewBoard(size int) *Board {
	cells := make([][]rune, size)
	for i := range cells {
		cells[i] = make([]rune, size)
		for j := range cells[i] {
			cells[i][j] = '.'
		}
	}
	return &Board{Cells: cells}
}
