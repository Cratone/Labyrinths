package domain

type PassageType byte

const (
	WallPassage PassageType = iota
	EmptyPassage
	SwampPassage
	SandPassage
	CoinPassage
	IcePassage
	PathPassage
)
