package infrastructure

import (
	"flag"
	"fmt"
	"os"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/application/handler"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw2-labyrinths/internal/domain"
)

func Launch() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	switch os.Args[1] {
	case "--help", "-h":
		printHelp()
	case "--version", "-V":
		printVersion()
	case "generate":
		err := ParseAndGenerate()
		if err != nil {
			panic(err)
		}
	case "solve":
		err := ParseAndSolve()
		if err != nil {
			panic(err)
		}
	case "restyle":
		err := ParseAndRestyle()
		if err != nil {
			panic(err)
		}
	default:
		panic("Invalid command")
	}
}

func printHelp() {
	fmt.Println("Usage: maze-app [-hV] [COMMAND]")
	fmt.Println("Maze generator and solver CLI application.")
	fmt.Println("  -h, --help      Show this help message and exit.")
	fmt.Println("  -V, --version   Print version information and exit.")
	fmt.Println("Commands:")
	fmt.Println("  generate  Generate a maze with specified algorithm and dimensions.")
	fmt.Println("  solve     Solve a maze with specified algorithm and points.")
	fmt.Println("  restyle   Change the design of a maze.")
}

func printVersion() {
	fmt.Println("maze-app version 1.0.0")
}

func ParseAndGenerate() error {
	generateCmd := flag.NewFlagSet("generate", flag.ExitOnError)

	algorithm := generateCmd.String("algorithm", "", "Algorithm to generate the maze")
	algorithmShort := generateCmd.String("a", "", "Algorithm to generate the maze (short)")
	width := generateCmd.Int("width", 10, "Width of the maze")
	widthShort := generateCmd.Int("w", 10, "Width of the maze (short)")
	height := generateCmd.Int("height", 10, "Height of the maze")
	heightShort := generateCmd.Int("h", 10, "Height of the maze (short)")
	output := generateCmd.String("output", "", "Output file for the generated maze")
	outputShort := generateCmd.String("o", "", "Output file for the generated maze (short)")
	newStyle := generateCmd.Bool("new_style", false, "Use new style for drawing a maze")
	probability := generateCmd.Float64("probability", 0, "Probability of the difficulty passage")
	generateCmd.Parse(os.Args[2:])

	if *algorithm == "" && *algorithmShort != "" {
		*algorithm = *algorithmShort
	}
	if *width == 10 && *widthShort != 10 {
		*width = *widthShort
	}
	if *height == 10 && *heightShort != 10 {
		*height = *heightShort
	}
	if *output == "" && *outputShort != "" {
		*output = *outputShort
	}

	printer := GetPrinter(*output)
	return handler.Generate(*algorithm, *width, *height, *newStyle, *probability, printer)
}

func ParseAndSolve() error {
	solveCmd := flag.NewFlagSet("solve", flag.ExitOnError)

	algorithm := solveCmd.String("algorithm", "", "Algorithm to solve the maze")
	algorithmShort := solveCmd.String("a", "", "Algorithm to solve the maze (short)")
	file := solveCmd.String("file", "", "Input file for maze")
	fileShort := solveCmd.String("f", "", "Input file for maze (short)")
	start := solveCmd.String("start", "", "Start coordination")
	startShort := solveCmd.String("s", "", "Start coordination (short)")
	end := solveCmd.String("end", "", "End Coordination")
	endShort := solveCmd.String("e", "", "End Coordination (short)")
	output := solveCmd.String("output", "", "Output file for the solved maze")
	outputShort := solveCmd.String("o", "", "Output file for the solved maze (short)")
	newStyle := solveCmd.Bool("new_style", false, "Use new style for drawing a maze")
	solveCmd.Parse(os.Args[2:])

	if *algorithm == "" && *algorithmShort != "" {
		*algorithm = *algorithmShort
	}
	if *file == "" && *fileShort != "" {
		*file = *fileShort
	}
	if *start == "" && *startShort != "" {
		*start = *startShort
	}
	if *end == "" && *endShort != "" {
		*end = *endShort
	}
	if *output == "" && *outputShort != "" {
		*output = *outputShort
	}

	reader := FileReader{FilePath: *file}

	printer := GetPrinter(*output)

	startCoord, err := ParseCoord(*start)
	if err != nil {
		return nil
	}
	endCoord, err := ParseCoord(*end)
	if err != nil {
		return nil
	}

	return handler.Solve(*algorithm, startCoord, endCoord, *newStyle, reader, printer)
}

func ParseAndRestyle() error {
	restyleCmd := flag.NewFlagSet("restyle", flag.ExitOnError)

	file := restyleCmd.String("file", "", "Input file for maze")
	fileShort := restyleCmd.String("f", "", "Input file for maze (short)")
	output := restyleCmd.String("output", "", "Output file for the restyled maze")
	outputShort := restyleCmd.String("o", "", "Output file for the restyled maze (short)")
	newToOld := restyleCmd.Bool("new_to_old", false, "Restyle from new to old")
	restyleCmd.Parse(os.Args[2:])

	if *file == "" && *fileShort != "" {
		*file = *fileShort
	}
	if *output == "" && *outputShort != "" {
		*output = *outputShort
	}

	reader := FileReader{FilePath: *file}
	printer := GetPrinter(*output)

	return handler.Restyle(*newToOld, reader, printer)
}

func GetPrinter(outputPath string) handler.Printer {
	if outputPath == "" {
		return ConsolePrinter{}
	}
	return FilePrinter{FilePath: outputPath}
}

func ParseCoord(coordStr string) (domain.Coord, error) {
	var x, y int
	_, err := fmt.Sscanf(coordStr, "%d,%d", &x, &y)
	if err != nil {
		fmt.Printf("Invalid point format: %s, expected format: x,y\n", coordStr)
		return domain.Coord{}, err
	}
	return domain.Coord{X: x, Y: y}, nil
}
