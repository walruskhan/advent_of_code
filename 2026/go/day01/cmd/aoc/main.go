package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/walruskhan/advent_of_code/2026/day01/part01"
	"github.com/walruskhan/advent_of_code/2026/day01/part02"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: aoc -p 1 -f input.txt")
	}

	var part = flag.Int("p", 1, "What part of problem to run?")
	var inputPath = flag.String("f", "example01.txt", "Input data")

	flag.Parse()

	if part == nil {
		fmt.Fprintf(os.Stderr, "Invalid part flag, use an integer like 1, 2... n")
		os.Exit(2) // invalid arg
	}

	if inputPath == nil {
		fmt.Fprintf(os.Stderr, "Invalid input path, use a valid filepath")
		os.Exit(2) // invalid arg
	}

	if err := run(*part, *inputPath); err != nil {
		log.Fatalf("error:", err)
	}
}

func run(part int, inputPath string) error {
	var ctx, stop = signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	f, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	switch part {
	case 1:
		return part01.Run(ctx, f)
	case 2:
		return part02.Run(ctx, f)
	default:
		fmt.Fprintf(os.Stderr, "Unimplemented part %d", part)
		os.Exit(1)
	}

	return nil
}
