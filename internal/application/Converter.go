package application

import (
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/domain"
)

type Converter struct {
	CellSize        int
	StringToCell    map[string]domain.CellType
	CellToString    map[domain.CellType]string
	StringToPassage map[string]domain.PassageType
	PassageToString map[domain.PassageType]string
}

func CreateConverter(cellToString map[domain.CellType]string, passageToString map[domain.PassageType]string) Converter {
	stringToCell := make(map[string]domain.CellType)
	for k, v := range cellToString {
		stringToCell[v] = k
	}

	stringToPassage := make(map[string]domain.PassageType)
	for k, v := range passageToString {
		stringToPassage[v] = k
	}

	return Converter{
		CellSize:        len([]rune(cellToString[domain.EmptyCell])),
		CellToString:    cellToString,
		StringToCell:    stringToCell,
		PassageToString: passageToString,
		StringToPassage: stringToPassage,
	}
}

func (c Converter) ConvertMazeToString(maze domain.Maze) string {
	sb := strings.Builder{}

	for i := 0; i < 2*maze.Width+1; i++ {
		sb.WriteString(c.PassageToString[domain.WallPassage])
	}
	sb.WriteString("\n")

	for i, row := range maze.Cells {
		sb.WriteString(c.PassageToString[domain.WallPassage])
		for j, cell := range row {
			sb.WriteString(c.CellToString[cell])
			if j < maze.Width-1 {
				sb.WriteString(c.PassageToString[maze.HorizontalPassages[i][j]])
			}
		}
		sb.WriteString(c.PassageToString[domain.WallPassage])
		sb.WriteString("\n")

		sb.WriteString(c.PassageToString[domain.WallPassage])
		if i < maze.Height-1 {
			for j := range row {
				sb.WriteString(c.PassageToString[maze.VerticalPassages[i][j]])
				sb.WriteString(c.PassageToString[domain.WallPassage])
			}
		} else {
			for j := 0; j < maze.Width; j++ {
				sb.WriteString(c.PassageToString[domain.WallPassage])
				sb.WriteString(c.PassageToString[domain.WallPassage])
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

func (c Converter) ConvertStringToMaze(text string) domain.Maze {
	splitText := strings.Split(strings.Replace(text, "\r", "", -1), "\n")

	if splitText[len(splitText)-1] == "" {
		splitText = splitText[:len(splitText)-1]
	}

	width := (len([]rune(splitText[0]))) / c.CellSize / 2
	height := len(splitText) / 2
	maze := CreateMazeWithAllWalls(height, width)

	for i, line := range splitText {
		if i%2 == 1 {
			runeLine := []rune(line)
			for j := 0; j < width; j++ {
				runes := runeLine[(2*j+1)*c.CellSize : (2*j+2)*c.CellSize]
				cellType := c.StringToCell[string(runes)]
				maze.Cells[i/2][j] = cellType
			}

			for j := 0; j < width-1; j++ {
				runes := runeLine[(2*j+2)*c.CellSize : (2*j+3)*c.CellSize]
				passageType := c.StringToPassage[string(runes)]
				maze.HorizontalPassages[i/2][j] = passageType
			}
		} else if i == 0 || i == len(splitText)-1 {
			continue
		} else {
			runeLine := []rune(line)
			for j := 0; j < width; j++ {
				runes := runeLine[(2*j+1)*c.CellSize : (2*j+2)*c.CellSize]
				passageType := c.StringToPassage[string(runes)]
				maze.VerticalPassages[i/2-1][j] = passageType
			}
		}
	}

	return maze
}
