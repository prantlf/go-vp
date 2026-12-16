package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	toml "github.com/pelletier/go-toml/v2"
	debug "github.com/prantlf/go-debug"
	osutil "github.com/prantlf/go-osutil"
)

type cargoManifest struct {
	Package struct {
		Name           string `toml:"name"`
		Version        string `toml:"version"`
		ProductVersion string `toml:"product-version"`
	} `toml:"package"`
}

func setCargoVersion(ver string, prod string, pkgDir string, opts *Opts) error {
	cargoFile := filepath.Join(pkgDir, "Cargo.toml")
	if !fileExists(cargoFile) {
		return nil
	}
	cargoVersion := false

	cargoLines, err := readLinesFromFile(cargoFile)
	if err != nil {
		return err
	}
	lckFile := filepath.Join(pkgDir, "Cargo.lock")
	lckIs := fileExists(lckFile)
	var lckLines []string
	lckVersion := false
	if lckIs {
		if lckLines, err = readLinesFromFile(lckFile); err != nil {
			return err
		}
	}

	d.Log(`setting cargo version to "%s"`, ver)
	for i, line := range cargoLines {
		if strings.HasPrefix(line, `version = "`) {
			cargoLines[i] = `version = "` + ver + `"`
			cargoVersion = true
			break
		}
	}
	if prod != "" {
		for i, line := range cargoLines {
			if strings.HasPrefix(line, `product-version = "`) {
				cargoLines[i] = `product-version = "` + prod + `"`
				break
			}
		}
	}

	if lckIs {
		cargo, err := readCargo(cargoFile)
		if err != nil {
			return err
		}
		nameLine := `name = "` + cargo.Package.Name + `"`
		thisPackage := false
		for i, line := range lckLines {
			if thisPackage {
				if strings.HasPrefix(line, `name = "`) {
					thisPackage = false
				} else if strings.HasPrefix(line, `version = "`) {
					lckLines[i] = `version = "` + ver + `"`
					lckVersion = true
					break
				}
			} else if line == nameLine {
				thisPackage = true
			}
		}
	}

	if !cargoVersion {
		return errors.New("version not found in Cargo.toml")
	}
	if lckIs && !lckVersion {
		return errors.New("version not found in Cargo.lock")
	}

	if !opts.DryRun {
		if err := writeLinesToFile(cargoFile, cargoLines); err != nil {
			return err
		}
		if lckIs {
			if err := writeLinesToFile(lckFile, lckLines); err != nil {
				return err
			}
		}
	}

	if opts.Verbose {
		mode := dryRunSuffix(opts)
		if lckIs {
			mode = ` and "` + debug.Rwd(lckFile) + `"` + mode
		}
		fmt.Printf("updated version in \"%s\"%s\n", debug.Rwd(cargoFile), mode)
	}
	return nil
}

func findCargo() (string, string, error) {
	if dir, file, ok := osutil.FindFile("Cargo.toml"); ok {
		return dir, file, nil
	}
	return "", "", errors.New("Cargo.toml not found")
}

func readCargo(file string) (*cargoManifest, error) {
	d.Log(`reading file "%s"`, d.Rwd(file))
	contents, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var cargo cargoManifest
	if err := toml.Unmarshal(contents, &cargo); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return &cargo, nil
}

// readLinesFromFile reads lines of a file without line breaks. If the file
// ends with a line break, the last line is an empty string.
func readLinesFromFile(file string) ([]string, error) {
	d.Log(`reading file "%s"`, d.Rwd(file))
	contents, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	text := strings.ReplaceAll(string(contents), "\r\n", "\n")
	return strings.Split(text, "\n"), nil
}

func writeLinesToFile(file string, lines []string) error {
	d.Log(`writing file "%s"`, d.Rwd(file))
	return os.WriteFile(file, []byte(strings.Join(lines, "\n")), 0o644)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func dryRunSuffix(opts *Opts) string {
	if opts.DryRun {
		return " (dry-run)"
	}
	return ""
}
