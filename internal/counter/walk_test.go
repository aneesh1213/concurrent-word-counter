package counter

import "testing"

func TestWalkFolderTotalMatchesWC(t *testing.T) {
	// NOTE: go test runs with cwd = internal/counter/,
	// so "testdata" resolves to internal/counter/testdata. Correct as-is.
	results, err := WalkFolder("testdata")
	if err != nil {
		t.Fatalf("WalkFolder: %v", err)
	}

	totals := SumResults(results)

	// From: wc -l -w -c internal/counter/testdata/*   → the "total" line
	const wantLines, wantWords, wantBytes = 318, 4040, 22148// ← REPLACE these three

	if totals.Bytes != wantBytes {
		t.Errorf("bytes: got %d, want %d", totals.Bytes, wantBytes)
	}
	if totals.Words != wantWords {
		t.Errorf("words: got %d, want %d", totals.Words, wantWords)
	}
	if totals.Lines != wantLines {
		t.Errorf("lines: got %d, want %d", totals.Lines, wantLines)
	}

	// Sanity check: see how many files were counted.
	// Compare with `ls internal/counter/testdata/ | wc -l`
	t.Logf("counted %d files", len(results))
}