package dnslast

import (
	"bufio"
	"os"
)

// ReadFile reads a text file completely line by line and returns a slice of strings
func ReadFile(filename string) ([]string, error) {
	readFile, err := os.Open(filename)

	if err != nil {
		return nil, err
	}

	fileScanner := bufio.NewScanner(readFile)
	fileScanner.Split(bufio.ScanLines)
	var fileLines []string

	for fileScanner.Scan() {
		fileLines = append(fileLines, fileScanner.Text())
	}

	err = readFile.Close()
	if err != nil {
		return fileLines, err
	}

	return fileLines, nil
}
