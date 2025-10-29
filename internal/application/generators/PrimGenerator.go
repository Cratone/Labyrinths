package generators

import (
	"math/rand"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/domain"
)

type PrimGenerator struct{}

func (g PrimGenerator) Generate(height, width int) domain.Maze {
	maze := application.CreateMazeWithAllWalls(height, width)
	randX := rand.Intn(height)
	randY := rand.Intn(width)
	processedCells := map[domain.Coord]struct{}{domain.Coord{X: randX, Y: randY}: struct{}{}}
	visited := make([][]bool, height)
	for i := 0; i < height; i++ {
		visited[i] = make([]bool, width)
	}
	visited[randX][randY] = true
	for len(processedCells) > 0 {
		var currentCell domain.Coord
		for cell := range processedCells {
			currentCell = cell
			break
		}
		adjacentCell, found := application.GetRandomAdjacentCellWithWall(maze, currentCell, visited)
		if found {
			application.RemoveWallBetweenCells(maze, currentCell, adjacentCell)
			processedCells[adjacentCell] = struct{}{}
			visited[adjacentCell.X][adjacentCell.Y] = true
		} else {
			delete(processedCells, currentCell)
		}
	}

	return maze
}
