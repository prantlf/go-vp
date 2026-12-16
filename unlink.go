package main

import (
	"fmt"
	"os"

	debug "github.com/prantlf/go-debug"
)

func unlink(linkPath string, moduleDir string, force bool) error {
	dlinkPath := d.Rwd(linkPath)
	d.Log(`checking existence of "%s"`, dlinkPath)
	info, err := os.Lstat(linkPath)
	if err != nil {
		fmt.Printf("the link \"%s\" does not exist\n", debug.Rwd(linkPath))
		return nil
	}

	d.Log(`checking if "%s" is a link`, dlinkPath)
	if info.Mode()&os.ModeSymlink == 0 {
		d.Log(`checking if "%s" is a directory`, dlinkPath)
		if info.IsDir() {
			return fmt.Errorf(`the path "%s" does not belong to a directory`, debug.Rwd(linkPath))
		}
		return fmt.Errorf(`the path "%s" does not belong to a link`, debug.Rwd(linkPath))
	}

	targetPath, err := resolveLink(linkPath)
	if err != nil {
		return err
	}
	if moduleDir != targetPath {
		if !force {
			return fmt.Errorf(`the link "%s" does not point to this module directory - if you want to remove it, force the operation`,
				debug.Rwd(linkPath))
		}
		d.Log(`the link target "%s" is not point this module directory "%s"`,
			d.Rwd(targetPath), d.Rwd(moduleDir))
	}

	fmt.Printf("removing the link \"%s\"\n", debug.Rwd(linkPath))
	return os.Remove(linkPath)
}
