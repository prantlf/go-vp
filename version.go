package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	pcre "github.com/GRbit/go-pcre/v2"
	semver "github.com/Masterminds/semver/v3"
	debug "github.com/prantlf/go-debug"
	github "github.com/prantlf/go-github"
	osutil "github.com/prantlf/go-osutil"
	semvut "github.com/prantlf/go-semvut"
	strutil "github.com/prantlf/go-strutil"
)

var reVerline = mustCompileRe(`^version ((?:0|[1-9]\d*)\.(?:0|[1-9]\d*)\.(?:0|[1-9]\d*)(?:-[.0-9A-Za-z-]+)?)`, 0)

var reProdline = mustCompileRe(`\(product ((?:0|[1-9]\d*)\.(?:0|[1-9]\d*)(?:\.(?:0|[1-9]\d*))?)\)`, 0)

var trimTrailing = &osutil.ExecuteOpts{TrimTrailingWhitespace: true}

func createVersion(version string, commit bool, tag bool, opts *Opts) (string, string, string, error) {
	vlang, node, rust, _, vmodDir := findPackageFile(opts)
	if vmodDir == "" && (!opts.Changes || opts.Bump) {
		return "", "", "", errors.New(errNoManifest)
	}

	var ver, prod, log string
	if opts.Changes {
		extraArgs := ""
		if opts.DryRun {
			extraArgs = "d"
		}
		if opts.TagPrefix != "v" {
			extraArgs += ` -t "` + opts.TagPrefix + `"`
		}
		if opts.PreRelease {
			extraArgs += " --pre-release"
		}
		if opts.PreID != "v" {
			extraArgs += ` --pre-id "` + opts.PreID + `"`
		}
		if opts.BumpMajor0 {
			extraArgs += " --bump-major-0"
		}
		if !opts.BumpProduct {
			extraArgs += " --no-bump-product"
		}
		if opts.NcArgs != "" {
			extraArgs += " " + opts.NcArgs
		}
		out, err := osutil.ExecuteOpt("newchanges -Nuv"+extraArgs, trimTrailing)
		if err != nil {
			return "", "", "", err
		}
		log = strutil.UntilLastNthLineNotEmpty(out, 2)
		line := strutil.LastLineNotEmpty(out)
		if opts.Verbose {
			fmt.Println(out)
		} else {
			fmt.Println(line)
		}
		if strings.HasPrefix(line, "no ") {
			return "", "", "", fail("version not upgraded", opts)
		}
		if ver, prod, err = parseNewVersion(line); err != nil {
			return "", "", "", err
		}
	} else {
		var err error
		if ver, prod, err = getNextVersion(version, vmodDir, opts.PreID, opts.BumpMajor0); err != nil {
			return "", "", "", err
		}
	}

	var reVertxt, reVernum, reProdtxt, reProdnum *regex
	if opts.Bump || len(opts.BumpFiles) > 0 {
		var err error
		if reVertxt, err = compileRe(opts.VersionDetect, pcre.CASELESS); err != nil {
			return "", "", "", err
		}
		defer reVertxt.free()
		if reVernum, err = compileRe(opts.VersionReplace, 0); err != nil {
			return "", "", "", err
		}
		defer reVernum.free()
		if reProdtxt, err = compileRe(opts.ProductDetect, pcre.CASELESS); err != nil {
			return "", "", "", err
		}
		defer reProdtxt.free()
		if reProdnum, err = compileRe(opts.ProductReplace, 0); err != nil {
			return "", "", "", err
		}
		defer reProdnum.free()
	}
	if opts.Bump {
		if vlang {
			vmodFile := filepath.Join(vmodDir, "v.mod")
			if err := updateVersion(vmodFile, reVertxt, reVernum, reProdtxt, reProdnum, ver, prod,
				true, opts); err != nil {
				return "", "", "", err
			}
		}
		if node {
			if err := setPackageVersion(ver, prod, vmodDir, opts); err != nil {
				return "", "", "", err
			}
		}
		if rust {
			if err := setCargoVersion(ver, prod, vmodDir, opts); err != nil {
				return "", "", "", err
			}
		}
	}
	for _, bumpFile := range opts.BumpFiles {
		if err := updateVersion(bumpFile, reVertxt, reVernum, reProdtxt, reProdnum, ver, prod, true,
			opts); err != nil {
			return "", "", "", err
		}
	}

	if err := doCommit(ver, prod, commit, tag, opts); err != nil {
		return "", "", "", err
	}

	return ver, prod, log, nil
}

// parseNewVersion extracts the version and the optional product version from
// the summary line printed by newchanges.
func parseNewVersion(line string) (string, string, error) {
	ver, ok := reVerline.groupText(line, 1)
	if !ok {
		return "", "", fmt.Errorf(`unexpected output of newchanges: "%s"`, line)
	}
	prod, _ := reProdline.groupText(line, 1)
	return ver, prod, nil
}

// fail returns the error or just prints the message if failures are disabled.
func fail(msg string, opts *Opts) error {
	if !opts.Failure {
		fmt.Println(msg)
		return nil
	}
	return errors.New(msg)
}

func skipCiFor(enabled bool, repoURL *string, check func(string) bool, suffix string) (string, error) {
	if !enabled {
		return "", nil
	}
	if *repoURL == "" {
		url, err := findGitURL()
		if err != nil {
			return "", err
		}
		*repoURL = url
	}
	if check(*repoURL) {
		return suffix, nil
	}
	return "", nil
}

func doCommit(ver string, prod string, commit bool, tag bool, opts *Opts) error {
	mode := dryRunSuffix(opts)

	tagver := opts.TagPrefix + ver
	label := ver
	if prod != "" {
		label = prod + " (" + ver + ")"
	}

	if !commit {
		fmt.Printf("prepared version %s for committing%s\n", label, mode)
		return nil
	}

	if tag {
		for _, name := range []string{tagver, prod} {
			if name == "" {
				continue
			}
			out, err := osutil.ExecuteOpt(`git tag -l "`+name+`"`, trimTrailing)
			if err != nil {
				return err
			}
			d.LogStr(out)
			if out != "" {
				return fail("tag "+name+" already exists", opts)
			}
		}
	}

	if opts.DryRun {
		product := ""
		if prod != "" {
			product = " (product " + prod + ")"
		}
		fmt.Printf("prepared version %s%s for committing%s\n", ver, product, mode)
		return nil
	}

	repoURL := ""
	commitSkipCi, err := skipCiFor(opts.CommitSkipCi, &repoURL, github.IsGitHub, " [skip ci]")
	if err != nil {
		return err
	}
	noVerify := ""
	if !opts.Verify {
		noVerify = " --no-verify"
	}
	out, err := osutil.Execute(`git commit` + noVerify + ` -am "` + label + commitSkipCi + `"`)
	if err != nil {
		return err
	}
	d.LogStr(out)
	fmt.Fprintln(os.Stderr)

	if tag {
		tagSkipCi, err := skipCiFor(opts.TagSkipCi, &repoURL, github.IsGitHub, " [skip ci]")
		if err != nil {
			return err
		}
		out, err := osutil.Execute(`git tag -a "` + tagver + `" -m "` + label + tagSkipCi + `"`)
		if err != nil {
			return err
		}
		d.LogStr(out)

		fmt.Printf("prepared version %s for pushing\n", label)
	} else {
		fmt.Printf("prepared version %s for tagging\n", label)
	}
	return nil
}

func parseVersion(ver string) (*semver.Version, error) {
	v, err := semver.StrictNewVersion(ver)
	if err != nil {
		return nil, fmt.Errorf(`Invalid version format for input "%s"`, ver)
	}
	return v, nil
}

func getNextVersion(newVer string, vmodDir string, preID string, bumpMajor0 bool) (string, string, error) {
	if newVer == "" {
		return "", "", errors.New("updating the changelog was disabled, specify the new version on the command line")
	}

	ver, thisProd, err := getCurrentVersion(vmodDir)
	if err != nil {
		return "", "", err
	}
	prod := computeNextProduct(thisProd)

	if newVer == "pre" {
		if ver == "" {
			return "", "", errors.New("package manifest contains no version")
		}
		origVer, err := parseVersion(ver)
		if err != nil {
			return "", "", err
		}
		return semvut.NextPreRelease(origVer, preID).String(), prod, nil
	}

	if increment, ok := getIncrement(newVer); ok {
		if ver == "" {
			return "", "", errors.New("package manifest contains no version")
		}
		origVer, err := parseVersion(ver)
		if err != nil {
			return "", "", err
		}
		if increment == semvut.Major && origVer.Major() == 0 && !bumpMajor0 {
			increment = semvut.Minor
		}
		return semvut.NextRelease(origVer, increment).String(), prod, nil
	}

	if _, err := parseVersion(newVer); err != nil {
		return "", "", err
	}
	if ver == newVer {
		return "", "", fmt.Errorf("%s is the current version", newVer)
	}
	return newVer, prod, nil
}

func getIncrement(version string) (semvut.Increment, bool) {
	switch version {
	case "major":
		return semvut.Major, true
	case "minor":
		return semvut.Minor, true
	case "patch":
		return semvut.Patch, true
	default:
		return 0, false
	}
}

func computeNextProduct(lastProduct string) string {
	if lastProduct == "" {
		return ""
	}

	parts := strings.Split(lastProduct, ".")
	numbers := make([]int, len(parts))
	for i, part := range parts {
		numbers[i], _ = strconv.Atoi(part)
	}
	switch len(numbers) {
	case 1:
		parts[0] = strconv.Itoa(numbers[0] + 1)
	case 2:
		if numbers[1] == 4 {
			parts[0] = strconv.Itoa(numbers[0] + 1)
			parts[1] = "1"
		} else {
			parts[1] = strconv.Itoa(numbers[1] + 1)
		}
	default:
		parts[2] = strconv.Itoa(numbers[2] + 1)
	}
	return strings.Join(parts, ".")
}

// replaceNumber replaces the number in line, ignoring the errors errNoMatch
// and errNoReplace. It returns true as the second value if the line changed.
func replaceNumber(re *regex, line string, with string) (string, bool, error) {
	newLine, err := re.replace(line, with)
	if err != nil {
		if errors.Is(err, errNoMatch) || errors.Is(err, errNoReplace) {
			return line, false, nil
		}
		return "", false, err
	}
	return newLine, true, nil
}

func updateVersion(file string, reVertxt *regex, reVernum *regex, reProdtxt *regex, reProdnum *regex,
	ver string, prod string, required bool, opts *Opts) error {
	dfile := d.Rwd(file)
	d.Log(`reading file "%s"`, dfile)
	contents, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	lines := splitIntoLines(string(contents))
	var b strings.Builder
	b.Grow(len(contents))
	foundProd := false
	foundVer := false
	updatedProd := false
	updatedVer := false

	for _, line := range lines {
		updatedLine := line
		if !(updatedProd && updatedVer) {
			isProd, err := reProdtxt.contains(line)
			if err != nil {
				return err
			}
			if isProd {
				if !updatedProd {
					newLine, updated, err := replaceNumber(reProdnum, line, prod)
					if err != nil {
						return err
					}
					if updated {
						d.LogStr(`product detected: "` + line + `"`)
						d.LogStr(`product updated:  "` + newLine + `"`)
						updatedLine = newLine
						updatedProd = true
					}
					foundProd = true
				}
			} else {
				isVer, err := reVertxt.contains(line)
				if err != nil {
					return err
				}
				if isVer && !updatedVer {
					newLine, updated, err := replaceNumber(reVernum, line, ver)
					if err != nil {
						return err
					}
					if updated {
						d.LogStr(`version detected: "` + line + `"`)
						d.LogStr(`version updated:  "` + newLine + `"`)
						updatedLine = newLine
						updatedVer = true
					}
					foundVer = true
				}
			}
		}
		b.WriteString(updatedLine)
		b.WriteByte('\n')
	}

	if !updatedProd {
		if foundProd {
			return fail(`product `+prod+` already exists in "`+debug.Rwd(file)+`"`, opts)
		}
		d.LogStr("file without a product number processed")
	}

	if !updatedVer {
		if required {
			rfile := debug.Rwd(file)
			if foundVer {
				return fail(`version `+ver+` already exists in "`+rfile+`"`, opts)
			}
			return fmt.Errorf(`version not found in "%s"`, rfile)
		}
		d.LogStr("skipping a file without a version number detected")
		return nil
	}

	if opts.Verbose {
		fmt.Printf("updated version in \"%s\"%s\n", debug.Rwd(file), dryRunSuffix(opts))
	}

	if !opts.DryRun {
		d.Log(`writing file "%s"`, dfile)
		return os.WriteFile(file, []byte(b.String()), 0o644)
	}
	return nil
}

// splitIntoLines splits s to lines separated by "\n", "\r\n" or "\r".
// A trailing line break doesn't produce an empty last line.
func splitIntoLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}
