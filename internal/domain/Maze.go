package domain

type Maze struct {
	Height             int
	Width              int
	Cells              [][]CellType
	HorizontalPassages [][]PassageType
	VerticalPassages   [][]PassageType
}
