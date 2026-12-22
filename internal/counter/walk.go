package counter

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type FileResult struct {
	Path 	string
	Counts 	WordcounterStruct
}



func WalkFolder(root string) ([]FileResult, error){
	results := []FileResult{}

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		// WalkDir itself hit a problem reaching this entry.
		//     Return the error → aborts the whole walk.
		if err != nil {
			return err;
		}

		// skip the directories

		if d.IsDir(){
			return nil
		}

		// (c) Skip dotfiles (.DS_Store, .git, etc). d.Name() is the basename,
		//     e.g. for "testdata/.DS_Store" d.Name() == ".DS_Store".
		if strings.HasPrefix(d.Name(), ".") {
			return nil
		}

		// (d) Count this file.
		counts, err := CountFile(path)

		// (e) Per-file error: log to stderr, skip this file, keep walking.
		//     Returning nil here (not err) is what stops one bad file
		//     from killing the whole folder.
		if err != nil {
			fmt.Fprintf(os.Stderr, "skip %s: %v\n", path, err)
			return nil
		}

		// (f) Record success. *counts copies the struct value.
		results = append(results, FileResult{
			Path:   path,
			Counts: *counts,
		})

		return nil
	})
	// walk level error comes
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", root, err)
	}

	return results, nil
}


// sumresults function adds up the total from every file resuklt

func SumResults(results []FileResult) WordcounterStruct {
	var totals WordcounterStruct
	for _, r := range results {
		totals.Lines += r.Counts.Lines
		totals.Words += r.Counts.Words
		totals.Bytes += r.Counts.Bytes
	}
	return totals
}