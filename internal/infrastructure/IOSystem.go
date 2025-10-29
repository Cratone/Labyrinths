package infrastructure

import (
	"fmt"
	"os"
)

type ConsolePrinter struct{}

func (cp ConsolePrinter) Print(text string) error {
	fmt.Println(text)
	return nil
}

type FilePrinter struct {
	FilePath string
}

func (fp FilePrinter) Print(text string) error {
	err := os.WriteFile(fp.FilePath, []byte(text), 0644)
	return err
}

type FileReader struct {
	FilePath string
}

func (fr FileReader) Read() (string, error) {
	data, err := os.ReadFile(fr.FilePath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
