package main

import (
	"fmt"
	"os"
	"sort"

	"concurrent-word-counter/internal/counter"
)

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}

	results, err := counter.WalkFolder(root)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// Deterministic output: sort by path before printing.
	// In Step 3 workers finish in random order — this sort makes
	// 1-worker and 8-worker output diffable byte-for-byte.
	sort.Slice(results, func(i, j int) bool {
		return results[i].Path < results[j].Path
	})

	for _, r := range results {
		fmt.Printf("%6d %6d %6d  %s\n",
			r.Counts.Lines, r.Counts.Words, r.Counts.Bytes, r.Path)
	}

	totals := counter.SumResults(results)
	fmt.Printf("%6d %6d %6d  TOTAL\n",
		totals.Lines, totals.Words, totals.Bytes)
}