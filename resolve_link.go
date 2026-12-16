package main

import (
	"fmt"
	"os"

	debug "github.com/prantlf/go-debug"
)

func resolveLink(path string) (string, error) {
	d.Log(`resolving the link "%s"`, d.Rwd(path))
	fullPath, err := os.Readlink(path)
	if err != nil {
		return "", fmt.Errorf(`resolving the link "%s" failed: %w`, debug.Rwd(path), err)
	}
	d.Log(`resolved to "%s"`, d.Rwd(fullPath))
	return fullPath, nil
}
