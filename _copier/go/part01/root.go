package part01

import (
	"bufio"
	"context"
	"fmt"
	"io"
)

func Run(ctx context.Context, reader io.Reader) error {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Printf("Read: '%s'", line)
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}
