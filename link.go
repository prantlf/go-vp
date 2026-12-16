package main

import (
	"fmt"
	"os"

	debug "github.com/prantlf/go-debug"
)

func link(linkPath string, moduleDir string, force bool) error {
	dlinkPath := d.Rwd(linkPath)
	d.Log(`checking existence of "%s"`, dlinkPath)
	if info, err := os.Lstat(linkPath); err == nil {
		d.Log(`checking if "%s" is a link`, dlinkPath)
		if info.Mode()&os.ModeSymlink != 0 {
			targetPath, err := resolveLink(linkPath)
			if err != nil {
				return err
			}
			if moduleDir == targetPath {
				fmt.Printf("the link \"%s\" already points to this module directory\n", debug.Rwd(linkPath))
				return nil
			}

			if !force {
				return fmt.Errorf(`a link "%s" already points to "%s" - if you want to replace it, force the operation`,
					debug.Rwd(linkPath), debug.Rwd(targetPath))
			}
			fmt.Printf("removing the link \"%s\"\n", debug.Rwd(linkPath))
			if err := os.Remove(linkPath); err != nil {
				return err
			}
		} else if info.IsDir() {
			fmt.Printf("removing the directory \"%s\"\n", debug.Rwd(linkPath))
			if err := os.RemoveAll(linkPath); err != nil {
				return err
			}
		}
	}

	fmt.Printf("creating the link \"%s\"\n", debug.Rwd(linkPath))
	return os.Symlink(moduleDir, linkPath)
}
