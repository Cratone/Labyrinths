package handler

import (
	"errors"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/application/generators"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/application/solvers"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/domain"
)

var (
	oldStyleCellToString    = map[domain.CellType]string{domain.EmptyCell: " ", domain.StartCell: "O", domain.EndCell: "X", domain.PathCell: "."}
	oldStylePassageToString = map[domain.PassageType]string{domain.WallPassage: "#", domain.EmptyPassage: " ", domain.PathPassage: ".", domain.SandPassage: "S", domain.CoinPassage: "C", domain.IcePassage: "I", domain.SwampPassage: "W"}
	oldStyleConverter       = application.CreateConverter(oldStyleCellToString, oldStylePassageToString)

	newStyleCellToString    = map[domain.CellType]string{domain.EmptyCell: "  ", domain.StartCell: "● ", domain.EndCell: "❯❮", domain.PathCell: "◦◦"}
	newStylePassageToString = map[domain.PassageType]string{domain.WallPassage: "██", domain.EmptyPassage: "  ", domain.PathPassage: "◦◦", domain.SandPassage: "░░", domain.CoinPassage: "◎ ", domain.IcePassage: "▨ ", domain.SwampPassage: "〰⁣"}
	newStyleConverter       = application.CreateConverter(newStyleCellToString, newStylePassageToString)
)

type Generator interface {
	Generate(height int, width int) domain.Maze
}

type Solver interface {
	Solve(maze domain.Maze, start domain.Coord, end domain.Coord) domain.Path
}

type Reader interface {
	Read() (string, error)
}

type Printer interface {
	Print(text string) error
}

func Generate(algorithm string, width int, height int, newStyle bool, probability float64, printer Printer) error {
	var generator Generator
	switch {
	case algorithm == "dfs":
		generator = generators.DFSGenerator{}
	case algorithm == "prim":
		generator = generators.PrimGenerator{}
	case algorithm == "eller":
		generator = generators.EllerGenerator{}
	default:
		return errors.New("unknown generation algorithm")
	}
	maze := generator.Generate(height, width)

	application.AddDifferentTypesOfPassages(maze, probability)

	var converter application.Converter
	if newStyle {
		converter = newStyleConverter
	} else {
		converter = oldStyleConverter
	}
	text := converter.ConvertMazeToString(maze)

	return printer.Print(text)
}

func Solve(algorithm string, start domain.Coord, end domain.Coord, newStyle bool, reader Reader, printer Printer) error {
	mazeStr, err := reader.Read()
	if err != nil {
		return err
	}

	var converter application.Converter
	if newStyle {
		converter = newStyleConverter
	} else {
		converter = oldStyleConverter
	}
	maze := converter.ConvertStringToMaze(mazeStr)

	var solver Solver
	switch algorithm {
	case "astar":
		solver = solvers.AStarSolver{}
	case "dijkstra":
		solver = solvers.DijkstraSolver{}
	case "bellman-ford":
		solver = solvers.BellmanFordSolver{}
	default:
		return errors.New("unknown solving algorithm")
	}
	path := solver.Solve(maze, start, end)

	application.PutPathOnMaze(maze, path)
	text := converter.ConvertMazeToString(maze)
	return printer.Print(text)
}

func Restyle(new_to_old bool, reader Reader, printer Printer) error {
	mazeStr, err := reader.Read()
	if err != nil {
		return err
	}

	var converter1, converter2 application.Converter
	if new_to_old {
		converter1 = newStyleConverter
		converter2 = oldStyleConverter
	} else {
		converter1 = oldStyleConverter
		converter2 = newStyleConverter
	}

	maze := converter1.ConvertStringToMaze(mazeStr)
	text := converter2.ConvertMazeToString(maze)
	return printer.Print(text)
}
