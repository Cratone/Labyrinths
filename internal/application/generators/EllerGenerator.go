package generators

import (
	"math/rand"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/domain"
)

type EllerGenerator struct{}

func (eg EllerGenerator) Generate(height, width int) domain.Maze {
	maze := application.CreateMazeWithAllWalls(height, width)

	parents := make(map[domain.Coord]domain.Coord)
	sizes := make(map[domain.Coord]int)
	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			coord := domain.Coord{X: i, Y: j}
			parents[coord] = coord
			sizes[coord] = 1
		}
	}

	for i := 0; i < height; i++ {
		for j := 0; j < width-1; j++ {
			cell1 := domain.Coord{X: i, Y: j}
			cell2 := domain.Coord{X: i, Y: j + 1}
			if find(parents, cell1) != find(parents, cell2) && (rand.Intn(2) == 0 || i == height-1) {
				maze.HorizontalPassages[i][j] = domain.EmptyPassage
				union(parents, sizes, cell1, cell2)
			}
		}

		hasDownPassage := make(map[domain.Coord]struct {
			Exists bool
			Cell   domain.Coord
		})

		if i < height-1 {
			for j := 0; j < width; j++ {
				cell := domain.Coord{X: i, Y: j}
				root := find(parents, cell)
				if _, exists := hasDownPassage[root]; !exists {
					hasDownPassage[root] = struct {
						Exists bool
						Cell   domain.Coord
					}{Exists: false, Cell: cell}
				}

				if rand.Intn(2) == 0 {
					maze.VerticalPassages[i][j] = domain.EmptyPassage
					parents[domain.Coord{X: i + 1, Y: j}] = root
					entry := hasDownPassage[root]
					entry.Exists = true
					hasDownPassage[root] = entry
				}
			}

			for root, entry := range hasDownPassage {
				if !entry.Exists {
					j := entry.Cell.Y
					maze.VerticalPassages[i][j] = domain.EmptyPassage
					parents[domain.Coord{X: i + 1, Y: j}] = root
				}
			}
		}
	}

	return maze
}

func find(parents map[domain.Coord]domain.Coord, cell domain.Coord) domain.Coord {
	if parents[cell] != cell {
		parents[cell] = find(parents, parents[cell])
	}
	return parents[cell]
}

func union(parents map[domain.Coord]domain.Coord, sizes map[domain.Coord]int, cell1, cell2 domain.Coord) {
	root1 := find(parents, cell1)
	root2 := find(parents, cell2)
	if root1 != root2 {
		if sizes[root1] < sizes[root2] {
			parents[root1] = root2
			sizes[root2] += sizes[root1]
		} else {
			parents[root2] = root1
			sizes[root1] += sizes[root2]
		}
	}
}
