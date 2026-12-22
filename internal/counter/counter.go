package counter

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)




type WordcounterStruct struct {
	Lines int
	Words int
	Bytes int
}


// countfile function for writing the paath 

func CountFile(path string) (*WordcounterStruct, error){

	file, err := os.Open(path);

	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}

	defer file.Close();

	// grab the file size over here 

	info, err := file.Stat();
	if err != nil {
		return nil, fmt.Errorf("stat %s: %w", path, err)
	}

	// initializing the returning word counter struct
	c := &WordcounterStruct{Bytes: int(info.Size())}

	// initialize the scanner for the reading the file
	scanner := bufio.NewScanner(file)
	
	// raising the scanner buffer 
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<20)

	// iterate over the files
	for scanner.Scan() {
		line := scanner.Text();
		// increment the line counter
		c.Lines++;

		// increment with the words as wekk
		c.Words += len(strings.Fields(line));
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	return c, nil
}
