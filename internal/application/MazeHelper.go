package application

import (
	"math/rand"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/domain"
)

func GetRandomAdjacentCellWithWall(maze domain.Maze, coord domain.Coord, visited [][]bool) (newCoord domain.Coord, found bool) {
	x := coord.X
	y := coord.Y
	possibleCells := []domain.Coord{}

	if x > 0 && maze.VerticalPassages[x-1][y] == domain.WallPassage && !visited[x-1][y] {
		possibleCells = append(possibleCells, domain.Coord{X: x - 1, Y: y})
	}
	if y < maze.Width-1 && maze.HorizontalPassages[x][y] == domain.WallPassage && !visited[x][y+1] {
		possibleCells = append(possibleCells, domain.Coord{X: x, Y: y + 1})
	}
	if x < maze.Height-1 && maze.VerticalPassages[x][y] == domain.WallPassage && !visited[x+1][y] {
		possibleCells = append(possibleCells, domain.Coord{X: x + 1, Y: y})
	}
	if y > 0 && maze.HorizontalPassages[x][y-1] == domain.WallPassage && !visited[x][y-1] {
		possibleCells = append(possibleCells, domain.Coord{X: x, Y: y - 1})
	}

	if len(possibleCells) == 0 {
		return domain.Coord{X: 0, Y: 0}, false
	}
	newCoord = possibleCells[rand.Intn(len(possibleCells))]
	return newCoord, true
}

func GetAdjacentCellsWithoutWall(maze domain.Maze, coord domain.Coord) []domain.Coord {
	x := coord.X
	y := coord.Y
	adjacentCells := []domain.Coord{}

	if x > 0 && maze.VerticalPassages[x-1][y] != domain.WallPassage {
		adjacentCells = append(adjacentCells, domain.Coord{X: x - 1, Y: y})
	}
	if y < maze.Width-1 && maze.HorizontalPassages[x][y] != domain.WallPassage {
		adjacentCells = append(adjacentCells, domain.Coord{X: x, Y: y + 1})
	}
	if x < maze.Height-1 && maze.VerticalPassages[x][y] != domain.WallPassage {
		adjacentCells = append(adjacentCells, domain.Coord{X: x + 1, Y: y})
	}
	if y > 0 && maze.HorizontalPassages[x][y-1] != domain.WallPassage {
		adjacentCells = append(adjacentCells, domain.Coord{X: x, Y: y - 1})
	}

	return adjacentCells
}

func RemoveWallBetweenCells(maze domain.Maze, cell1 domain.Coord, cell2 domain.Coord) {
	passageCoord, isHorizontal := GetPassageBetweenCells(cell1, cell2)
	if isHorizontal {
		maze.HorizontalPassages[passageCoord.X][passageCoord.Y] = domain.EmptyPassage
	} else {
		maze.VerticalPassages[passageCoord.X][passageCoord.Y] = domain.EmptyPassage
	}
}

func CreateMazeWithAllWalls(height, width int) domain.Maze {
	maze := domain.Maze{
		Height:             height,
		Width:              width,
		Cells:              make([][]domain.CellType, height),
		HorizontalPassages: make([][]domain.PassageType, height),
		VerticalPassages:   make([][]domain.PassageType, height-1),
	}
	for i := 0; i < height; i++ {
		maze.Cells[i] = make([]domain.CellType, width)
		maze.HorizontalPassages[i] = make([]domain.PassageType, width-1)
		if i != height-1 {
			maze.VerticalPassages[i] = make([]domain.PassageType, width)
		}
	}
	return maze
}

func GetPassageBetweenCells(cell1, cell2 domain.Coord) (passageCoord domain.Coord, isHorizontal bool) {
	passageCoord = domain.Coord{X: min(cell1.X, cell2.X), Y: min(cell1.Y, cell2.Y)}
	isHorizontal = (cell1.X == cell2.X)
	return passageCoord, isHorizontal
}

func AddDifferentTypesOfPassages(maze domain.Maze, probability float64) {
	types := []domain.PassageType{domain.SwampPassage, domain.SandPassage, domain.CoinPassage, domain.IcePassage}

	for i := 0; i < maze.Height; i++ {
		for j := 0; j < maze.Width-1; j++ {
			if maze.HorizontalPassages[i][j] == domain.EmptyPassage {
				if rand.Float64() < probability {
					maze.HorizontalPassages[i][j] = types[rand.Intn(len(types))]
				}
			}
		}
	}

	for i := 0; i < maze.Height-1; i++ {
		for j := 0; j < maze.Width; j++ {
			if maze.VerticalPassages[i][j] == domain.EmptyPassage {
				if rand.Float64() < probability {
					maze.VerticalPassages[i][j] = types[rand.Intn(len(types))]
				}
			}
		}
	}
}

func PutPathOnMaze(maze domain.Maze, path domain.Path) domain.Maze {
	prev := path.Coords[0]
	for _, coord := range path.Coords[1:] {
		passageCoord, isHorizontal := GetPassageBetweenCells(prev, coord)
		if isHorizontal {
			maze.HorizontalPassages[passageCoord.X][passageCoord.Y] = domain.PathPassage
		} else {
			maze.VerticalPassages[passageCoord.X][passageCoord.Y] = domain.PathPassage
		}

		maze.Cells[coord.X][coord.Y] = domain.PathCell
		prev = coord
	}

	maze.Cells[path.Coords[0].X][path.Coords[0].Y] = domain.StartCell
	maze.Cells[path.Coords[len(path.Coords)-1].X][path.Coords[len(path.Coords)-1].Y] = domain.EndCell

	return maze
}
