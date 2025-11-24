package tetromino

type Tetromino struct {
	Blocks [][2]int
}

func NewTetromino(blocks [][2]int) Tetromino {
	return Tetromino{Blocks: blocks}
}
