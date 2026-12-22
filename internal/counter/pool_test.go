package counter

import (
	"sort"
	"testing"
)

func sortResults(rs []FileResult) {
	sort.Slice(rs, func(i, j int) bool { return rs[i].Path < rs[j].Path })
}

func TestCountFolderMatchesSequential(t *testing.T) {
	seq, err := WalkFolder("testdata")
	if err != nil {
		t.Fatalf("WalkFolder: %v", err)
	}
	sortResults(seq)

	for _, w := range []int{1, 2, 4, 8} {
		conc, err := CountFolder("testdata", w)
		if err != nil {
			t.Fatalf("CountFolder(%d): %v", w, err)
		}
		sortResults(conc)

		if len(conc) != len(seq) {
			t.Fatalf("workers=%d: got %d results, want %d", w, len(conc), len(seq))
		}
		for i := range seq {
			if conc[i] != seq[i] {
				t.Errorf("workers=%d, file %s: got %+v, want %+v",
					w, seq[i].Path, conc[i], seq[i])
			}
		}
	}
}