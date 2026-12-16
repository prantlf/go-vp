package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	debug "github.com/prantlf/go-debug"
	osutil "github.com/prantlf/go-osutil"
)

func setPackageVersion(ver string, prod string, pkgDir string, opts *Opts) error {
	pkgFile := filepath.Join(pkgDir, "package.json")
	if !fileExists(pkgFile) {
		return nil
	}

	pkg, pkgText, err := readJSON(pkgFile)
	if err != nil {
		return err
	}
	d.Log(`setting package version to "%s"`, ver)
	updatedProd := false
	pkg.set("version", ver)
	if prod != "" {
		d.Log(`setting product version to "%s"`, prod)
		pkg.set("productVersion", prod)
		updatedProd = true
	}

	lckFile := filepath.Join(pkgDir, "package-lock.json")
	lckIs := fileExists(lckFile)
	var lck *jsonObject
	var lckText string
	if lckIs {
		if lck, lckText, err = readJSON(lckFile); err != nil {
			return err
		}
		d.Log(`setting package lock version to "%s"`, ver)
		lck.set("version", ver)
		if pkgs, ok := lck.get("packages"); ok {
			pkgsObj, ok := pkgs.(*jsonObject)
			if !ok {
				return errors.New(`"packages" in package-lock.json is not an object`)
			}
			if root, ok := pkgsObj.get(""); ok {
				rootObj, ok := root.(*jsonObject)
				if !ok {
					return errors.New(`"packages.""" in package-lock.json is not an object`)
				}
				rootObj.set("version", ver)
			}
		}
	}

	if !opts.DryRun {
		d.LogStr("stringifying package.json")
		text, err := stringifyJSON(pkg)
		if err != nil {
			return err
		}
		if d.IsEnabled() {
			d.LogStr(text[:min(len(text), 250)])
		}
		d.Log(`writing file "%s"`, d.Rwd(pkgFile))
		if err := writeJSON(pkgFile, text, pkgText); err != nil {
			return err
		}

		if lckIs {
			d.Log(`writing file "%s"`, d.Rwd(lckFile))
			text2, err := stringifyJSON(lck)
			if err != nil {
				return err
			}
			if err := writeJSON(lckFile, text2, lckText); err != nil {
				return err
			}
		}
	}

	if opts.Verbose {
		mode := dryRunSuffix(opts)
		if lckIs {
			mode = ` and "` + debug.Rwd(lckFile) + `"` + mode
		}
		andProd := ""
		if updatedProd {
			andProd = " and product"
		}
		fmt.Printf("updated version%s in \"%s\"%s\n", andProd, debug.Rwd(pkgFile), mode)
	}
	return nil
}

// writeJSON writes the text to the file, appending a line break, if the
// original text ended with one.
func writeJSON(file string, text string, origText string) error {
	if strings.HasSuffix(origText, "\n") {
		text += "\n"
	}
	return os.WriteFile(file, []byte(text), 0o644)
}

func publishPackage(ver string, opts *Opts) (err error) {
	if _, _, err := findPackage(); err != nil {
		return nil
	}

	wasAuthenticated, globNpmrc, npmrc, err := authenticate(opts)
	if err != nil {
		return err
	}
	defer func() {
		if wasAuthenticated {
			if err := setAuthToken(globNpmrc, npmrc, ""); err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
	}()

	confirmed := opts.Yes
	if !confirmed {
		if confirmed, err = confirm("publish version " + ver + dryRunSuffix(opts)); err != nil {
			return err
		}
	}
	if confirmed {
		extraArgs := " --quiet"
		if opts.Verbose {
			extraArgs = " --verbose"
		}
		if opts.DryRun {
			extraArgs += " --dry-run"
		}
		out, err := osutil.Execute("npm publish --access public" + extraArgs)
		if err != nil {
			return err
		}
		fmt.Println(out)
	}
	return nil
}

func authenticate(opts *Opts) (bool, string, []string, error) {
	isAuthenticated := false
	var npmrc []string
	home, err := os.UserHomeDir()
	if err != nil {
		return false, "", nil, err
	}
	globNpmrc := filepath.Join(home, ".npmrc")
	if fileExists(globNpmrc) {
		if npmrc, err = readNpmrc(globNpmrc); err != nil {
			return false, "", nil, err
		}
		isAuthenticated = hasAuthToken(npmrc)
	}
	if !isAuthenticated {
		pkgDir, _, err := findPackage()
		if err != nil {
			return false, "", nil, err
		}
		locNpmrc := filepath.Join(pkgDir, ".npmrc")
		if fileExists(locNpmrc) {
			npmrc2, err := readNpmrc(locNpmrc)
			if err != nil {
				return false, "", nil, err
			}
			isAuthenticated = hasAuthToken(npmrc2)
		}
	}

	if isAuthenticated {
		return false, "", nil, nil
	}

	if opts.NpmAuth {
		token := opts.NpmToken
		if token == "" {
			if token, err = getNpmToken(); err != nil {
				return false, "", nil, err
			}
		}
		if err := setAuthToken(globNpmrc, npmrc, token); err != nil {
			return false, "", nil, err
		}
	}

	return true, globNpmrc, npmrc, nil
}

func readNpmrc(file string) ([]string, error) {
	d.Log(`reading "%s"`, file)
	contents, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var lines []string
	scanner := bufio.NewScanner(strings.NewReader(string(contents)))
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func hasAuthToken(npmrc []string) bool {
	for _, line := range npmrc {
		if strings.Contains(line, "//registry.npmjs.org/:_authToken") {
			d.LogStr("is authenticated")
			return true
		}
		d.Log(`ignoring line "%s"`, line)
	}
	d.LogStr("is not authenticated")
	return false
}

func setAuthToken(file string, lines []string, token string) error {
	d.Log(`creating "%s"`, file)
	var b strings.Builder
	d.LogStr("writing new contents")
	for _, line := range lines {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	if token != "" {
		b.WriteString("//registry.npmjs.org/:_authToken=")
		b.WriteString(token)
		b.WriteByte('\n')
	}
	if err := os.WriteFile(file, []byte(b.String()), 0o600); err != nil {
		return err
	}
	d.LogStr("file written")
	return nil
}

func findPackage() (string, string, error) {
	if dir, file, ok := osutil.FindFile("package.json"); ok {
		return dir, file, nil
	}
	return "", "", errors.New("package.json not found")
}

// readJSON reads and parses a JSON file. It returns the original text too.
func readJSON(file string) (*jsonObject, string, error) {
	d.Log(`reading file "%s"`, d.Rwd(file))
	contents, err := os.ReadFile(file)
	if err != nil {
		return nil, "", err
	}
	text := string(contents)
	if d.IsEnabled() {
		d.LogStr(text[:min(len(text), 250)])
	}
	d.LogStr("parsing package.json")
	obj, err := parseJSON(text)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", file, err)
	}
	return obj, text, nil
}

func getNpmToken() (string, error) {
	if token, ok := os.LookupEnv("NODE_AUTH_TOKEN"); ok {
		return token, nil
	}
	if token, ok := os.LookupEnv("NPM_TOKEN"); ok {
		return token, nil
	}
	return "", errors.New("neither NODE_AUTH_TOKEN nor NPM_TOKEN found")
}
