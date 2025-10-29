package solvers

import (
	"container/heap"
	"math"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/domain"
)

type AStarSolver struct{}

func (s AStarSolver) Solve(maze domain.Maze, start domain.Coord, end domain.Coord) domain.Path {
	dist := make(map[domain.Coord]int)
	for i := 0; i < maze.Height; i++ {
		for j := 0; j < maze.Width; j++ {
			dist[domain.Coord{X: j, Y: i}] = math.MaxInt64
		}
	}
	dist[start] = 0

	pq := make(PriorityQueue, 0)
	heap.Init(&pq)
	heap.Push(&pq, &Item{Coord: start, Distance: 0})

	visited := make(map[domain.Coord]bool)
	prev := make(map[domain.Coord]domain.Coord)

	for pq.Len() > 0 {
		coord := heap.Pop(&pq).(*Item).Coord
		if visited[coord] {
			continue
		}
		visited[coord] = true

		if coord == end {
			return GetPath(prev, start, end)
		}

		for _, newCoord := range application.GetAdjacentCellsWithoutWall(maze, coord) {
			if visited[newCoord] {
				continue
			}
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
				heap.Push(&pq, &Item{Coord: newCoord, Distance: dist[newCoord] + Heuristic(newCoord, end)})
				prev[newCoord] = coord
			}
		}
	}

	panic("No path found")
}

func Heuristic(a, b domain.Coord) int {
	return int(math.Abs(float64(a.X-b.X))) + int(math.Abs(float64(a.Y-b.Y)))
}
