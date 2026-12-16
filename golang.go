package main

import (
	"errors"
	"strings"

	osutil "github.com/prantlf/go-osutil"
)

func findGomod() (string, string, error) {
	if dir, file, ok := osutil.FindFile("go.mod"); ok {
		return dir, file, nil
	}
	return "", "", errors.New("go.mod not found")
}

func readGomodName(file string) (string, error) {
	lines, err := readLinesFromFile(file)
	if err != nil {
		return "", err
	}
	if len(lines) > 0 {
		line := lines[0]
		if lastSlash := strings.LastIndexByte(line, '/'); lastSlash > 0 {
			return line[lastSlash+1:], nil
		}
	}
	return "", nil
}
