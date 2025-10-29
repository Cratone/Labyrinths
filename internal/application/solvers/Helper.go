package solvers

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/domain"
)

var weights = map[domain.PassageType]int{
	domain.EmptyPassage: 3,
	domain.CoinPassage:  1,
	domain.IcePassage:   2,
	domain.SandPassage:  4,
	domain.SwampPassage: 5,
}

type Item struct {
	Coord    domain.Coord
	Distance int
	Index    int
}

type PriorityQueue []*Item

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].Distance < pq[j].Distance
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].Index = i
	pq[j].Index = j
}

func (pq *PriorityQueue) Push(x interface{}) {
	n := len(*pq)
	item := x.(*Item)
	item.Index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.Index--
	*pq = old[0 : n-1]
	return item
}

func GetPath(prev map[domain.Coord]domain.Coord, start domain.Coord, end domain.Coord) domain.Path {
	pathCoords := []domain.Coord{}
	for curr := end; curr != start; curr = prev[curr] {
		pathCoords = append(pathCoords, curr)
	}
	pathCoords = append(pathCoords, start)

	path := domain.Path{Coords: make([]domain.Coord, 0, len(pathCoords))}
	for i := len(pathCoords) - 1; i >= 0; i-- {
		path.Coords = append(path.Coords, pathCoords[i])
	}
	return path
}
