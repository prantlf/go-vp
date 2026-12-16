package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	debug "github.com/prantlf/go-debug"
	github "github.com/prantlf/go-github"
)

var d = debug.NewDebug("vp")

const errNoManifest = "neither v.mod nor package.json nor Cargo.toml nor go.mod was found"

func getLink(forcedName string, force bool) (string, string, error) {
	scope, name, moduleDir, _, err := analyseModule(force)
	if err != nil {
		return "", "", err
	}
	fullName := ""
	if name != "" {
		if scope == "vlang" {
			fullName = name
		} else {
			fullName = scope + "." + name
		}
	}
	d.Log(`inferred "%s" as the package name`, fullName)

	if forcedName != "" {
		if fullName != "" && forcedName != fullName {
			if !force {
				return "", "", fmt.Errorf(`the entered package name "%s" differs from the inferred one "%s" - if you want to continue with the entered name, force the operation`,
					forcedName, fullName)
			}
			d.Log(`the entered package name "%s" differs from the inferred one "%s"`,
				forcedName, fullName)
		}
		fullName = forcedName
	}
	if fullName == "" {
		return "", "", errors.New("the package name cannot be inferred from the git configuration - if you want to continue, enter one explicitly and force the operation")
	}

	vmodulesDir, err := getVmodulesDir()
	if err != nil {
		return "", "", err
	}
	linkPath := filepath.Join(vmodulesDir, strings.ReplaceAll(fullName, ".", string(os.PathSeparator)))
	d.Log(`link "%s" computed for the directory "%s"`, d.Rwd(linkPath), d.Rwd(moduleDir))
	return linkPath, moduleDir, nil
}

// getVmodulesDir returns the directory with globally installed V modules,
// which can be overridden by the environment variable VMODULES.
func getVmodulesDir() (string, error) {
	if dirs := os.Getenv("VMODULES"); dirs != "" {
		return filepath.SplitList(dirs)[0], nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".vmodules"), nil
}

func analyseModule(force bool) (string, string, string, *manifest, error) {
	vmodDir, _, m, err := getManifest()
	if err != nil {
		return "", "", "", nil, err
	}

	gitPath, err := github.FindGit()
	if err != nil {
		if force {
			d.LogStr(err.Error())
			return "", "", vmodDir, m, nil
		}
		return "", "", "", nil, err
	}
	repoPath, err := github.GetRepoPath(gitPath)
	if err != nil {
		if force {
			d.LogStr(err.Error())
			return "", "", vmodDir, m, nil
		}
		return "", "", "", nil, err
	}

	scope, name, _ := strings.Cut(repoPath, "/")
	if name != m.name {
		d.Log(`name from the manifest "%s" differs from the repository "%s"`, m.name, name)
	}
	d.Log(`module "%s.%s" found in "%s"`, scope, m.name, d.Rwd(vmodDir))
	return scope, m.name, vmodDir, m, nil
}

// findPackageFile detects the kind of the package in the current directory
// or its ancestors. It returns flags for V, Node.js, Rust and Go packages
// and the directory with the package manifest.
func findPackageFile(opts *Opts) (bool, bool, bool, bool, string) {
	vdir := ""
	if opts.Vlang {
		vdir, _, _ = findManifest()
	}

	// If v.mod was found, other manifests are recognised only next to it.
	findOther := func(enabled bool, name string, find func() (string, string, error)) string {
		if !enabled {
			return ""
		}
		if vdir != "" {
			if fileExists(filepath.Join(vdir, name)) {
				return vdir
			}
			return ""
		}
		dir, _, _ := find()
		return dir
	}
	ndir := findOther(opts.Node, "package.json", findPackage)
	cdir := findOther(opts.Rust, "Cargo.toml", findCargo)
	gdir := findOther(opts.Golang, "go.mod", findGomod)

	switch {
	case vdir != "":
		return true, ndir != "", cdir != "", gdir != "", vdir
	case ndir != "":
		return false, true, cdir != "", gdir != "", ndir
	case cdir != "":
		return false, false, true, gdir != "", cdir
	case gdir != "":
		return false, false, false, true, gdir
	default:
		return false, false, false, false, ""
	}
}

func getCurrentVersion(vmodDir string) (string, string, error) {
	vmodFile := filepath.Join(vmodDir, "v.mod")
	if fileExists(vmodFile) {
		m, err := readManifest(vmodFile)
		if err != nil {
			return "", "", err
		}
		return m.version, "", nil
	}

	pkgFile := filepath.Join(vmodDir, "package.json")
	if fileExists(pkgFile) {
		pkg, _, err := readJSON(pkgFile)
		if err != nil {
			return "", "", err
		}
		ver, _, err := pkg.getString("version")
		if err != nil {
			return "", "", err
		}
		prod, _, err := pkg.getString("productVersion")
		if err != nil {
			return "", "", err
		}
		return ver, prod, nil
	}

	cargoFile := filepath.Join(vmodDir, "Cargo.toml")
	if fileExists(cargoFile) {
		cargo, err := readCargo(cargoFile)
		if err != nil {
			return "", "", err
		}
		return cargo.Package.Version, cargo.Package.ProductVersion, nil
	}

	gomodFile := filepath.Join(vmodDir, "go.mod")
	if fileExists(gomodFile) {
		// TODO: Find the version of a go module.
		return "", "", nil
	}

	return "", "", errors.New(errNoManifest)
}

func getName(opts *Opts) (string, error) {
	if opts.Name != "" {
		return opts.Name, nil
	}

	vlang, node, rust, _, vmodDir := findPackageFile(opts)
	if vmodDir == "" {
		return "", errors.New(errNoManifest)
	}

	if vlang {
		m, err := readManifest(filepath.Join(vmodDir, "v.mod"))
		if err != nil {
			return "", err
		}
		return m.name, nil
	}

	if node {
		pkg, _, err := readJSON(filepath.Join(vmodDir, "package.json"))
		if err != nil {
			return "", err
		}
		name, _, err := pkg.getString("name")
		return name, err
	}

	if rust {
		cargo, err := readCargo(filepath.Join(vmodDir, "Cargo.toml"))
		if err != nil {
			return "", err
		}
		return cargo.Package.Name, nil
	}

	return readGomodName(filepath.Join(vmodDir, "go.mod"))
}

func findGitURL() (string, error) {
	gitPath, err := github.FindGit()
	if err != nil {
		return "", err
	}
	return github.GetRepoURL(gitPath)
}
