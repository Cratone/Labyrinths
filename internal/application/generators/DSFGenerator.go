package generators

import (
	"math/rand"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/domain"
)

type DFSGenerator struct{}

func (g DFSGenerator) Generate(height, width int) domain.Maze {
	maze := application.CreateMazeWithAllWalls(height, width)
	randX := rand.Intn(height)
	randY := rand.Intn(width)
	processedCells := []domain.Coord{{X: randX, Y: randY}}
	visited := make([][]bool, height)
	for i := 0; i < height; i++ {
		visited[i] = make([]bool, width)
	}
	visited[randX][randY] = true

	for len(processedCells) > 0 {
		currentCell := processedCells[len(processedCells)-1]
		visited[currentCell.X][currentCell.Y] = true
		adjacentCell, found := application.GetRandomAdjacentCellWithWall(maze, currentCell, visited)
		if found {
			application.RemoveWallBetweenCells(maze, currentCell, adjacentCell)
			processedCells = append(processedCells, adjacentCell)
			visited[adjacentCell.X][adjacentCell.Y] = true
		} else {
			processedCells = processedCells[:len(processedCells)-1]
		}
	}

	return maze
}
