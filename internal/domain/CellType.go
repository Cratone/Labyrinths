package domain

type CellType byte

const (
	EmptyCell CellType = iota
	StartCell
	EndCell
	PathCell
)
