package part01

import (
	"bufio"
	"cmp"
	"context"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
)

type kvp struct {
	key int
	val int
}

func Run(ctx context.Context, reader io.Reader) error {
	scanner := bufio.NewScanner(reader)

	vals := make(map[int]int)

	for scanner.Scan() {
		line := scanner.Text()

		v, err := strconv.Atoi(line)
		if err != nil {
			return err
		}

		vals[v] = vals[v] + 1
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	keys := slices.Collect(maps.Keys(vals))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(vals[b], vals[a])
	})

	for _, k := range keys {
		fmt.Printf("k=%d, count=%d\n", k, vals[k])
	}

	product := keys[0]
	mostCommon := keys[1:3]
	for _, k := range mostCommon {
		product *= k
	}
	fmt.Printf("Result is: '%d'", product)

	return nil
}
