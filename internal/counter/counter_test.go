package counter

import "testing"


func TestCountFileMatchesWc(t *testing.T){
	got, err := CountFile("testdata/one.txt")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    // Paste the three numbers from `wc -l -w -c testdata/one.txt`:
    const wantLines, wantWords, wantBytes = 41, 534, 2760

    if got.Bytes != wantBytes {
        t.Errorf("bytes: got %d, want %d", got.Bytes, wantBytes)
    }
    if got.Words != wantWords {
        t.Errorf("words: got %d, want %d", got.Words, wantWords)
    }
    if got.Lines != wantLines {
        t.Errorf("lines: got %d, want %d", got.Lines, wantLines)
    }
}