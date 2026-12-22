package counter

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// CountFolder walks root and counts every regular non-dotfile using a pool
// of `workers` goroutines. Returns all results — caller sorts/prints.
//
// Same result set as WalkFolder(root) for any workers >= 1.
func CountFolder(root string, workers int) ([]FileResult, error) {
	if workers < 1 {
		workers = 1
	}

	// Fail fast if root is bogus — don't start goroutines for a dead path.
	if _, err := os.Stat(root); err != nil {
		return nil, fmt.Errorf("stat %s: %w", root, err)
	}

	jobs := make(chan string)
	results := make(chan FileResult)

	// --- Producer ---
	go func() {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				fmt.Fprintf(os.Stderr, "walk %s: %v\n", path, err)
				return nil // skip, keep walking
			}
			if d.IsDir() {
				return nil
			}
			if strings.HasPrefix(d.Name(), ".") {
				return nil
			}
			jobs <- path // blocks if all workers are busy — backpressure
			return nil
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "walk %s: %v\n", root, err)
		}
		close(jobs) // producer's last act — lets workers exit
	}()

	// --- Workers ---
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1) // before go
		go func() {
			defer wg.Done()
			for path := range jobs {
				counts, err := CountFile(path)
				if err != nil {
					fmt.Fprintf(os.Stderr, "skip %s: %v\n", path, err)
					continue
				}
				results <- FileResult{Path: path, Counts: *counts}
			}
		}()
	}

	// --- Closer ---
	go func() {
		wg.Wait()
		close(results)
	}()

	// --- Merger (this goroutine) ---
	collected := []FileResult{}
	for r := range results {
		collected = append(collected, r)
	}
	return collected, nil
}