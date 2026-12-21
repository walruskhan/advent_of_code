package part02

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
		return cmp.Or(
			cmp.Compare(vals[b], vals[a]),
			cmp.Compare(b, a))
	})

	leastCommon := keys[len(keys)-3:]
	product := leastCommon[0]

	for _, k := range leastCommon {
		fmt.Printf("k=%d, count=%d\n", k, vals[k])
	}

	for _, k := range leastCommon[1:] {
		product *= k
	}
	fmt.Printf("Result is: '%d'", product)

	return nil
}
