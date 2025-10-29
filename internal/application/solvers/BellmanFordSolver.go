package solvers

import (
	"math"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/domain"
)

type BellmanFordSolver struct{}

func (s BellmanFordSolver) Solve(maze domain.Maze, start domain.Coord, end domain.Coord) domain.Path {
	dist := make(map[domain.Coord]int)
	for i := 0; i < maze.Height; i++ {
		for j := 0; j < maze.Width; j++ {
			dist[domain.Coord{X: j, Y: i}] = math.MaxInt64
		}
	}
	dist[start] = 0

	prev := make(map[domain.Coord]domain.Coord)

	for i := 0; i < maze.Height*maze.Width-1; i++ {
		for i := 0; i < maze.Height; i++ {
			for j := 0; j < maze.Width; j++ {
				coord := domain.Coord{X: j, Y: i}
				if dist[coord] == math.MaxInt64 {
					continue
				}
				for _, newCoord := range application.GetAdjacentCellsWithoutWall(maze, coord) {
					passageCoord, isHorizontal := application.GetPassageBetweenCells(coord, newCoord)
					var passageType domain.PassageType
					if isHorizontal {
						passageType = maze.HorizontalPassages[passageCoord.X][passageCoord.Y]
					} else {
						passageType = maze.VerticalPassages[passageCoord.X][passageCoord.Y]
					}

					weight := weights[passageType]
					if dist[coord]+weight < dist[newCoord] {
						dist[newCoord] = dist[coord] + weight
						prev[newCoord] = coord
					}
				}
			}
		}
	}

	if dist[end] != math.MaxInt64 {
		return GetPath(prev, start, end)
	}

	panic("No path found")
}
