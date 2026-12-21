package part01

import (
	"context"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

func Run(ctx context.Context, inputPath string) error {
	inputBytes, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("Failed to read %s", inputPath)
	}
	var input = string(inputBytes)
	var charCount = utf8.RuneCountInString(input)
	var lineCount = strings.Count(input, "\n") + 1
	fmt.Printf("Read %d chars and %d lines\n", charCount, lineCount)

	return nil
}
