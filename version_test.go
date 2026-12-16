package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	pcre "github.com/GRbit/go-pcre/v2"
)

var (
	testOpts = func() *Opts {
		opts := defaultOpts()
		opts.DryRun = true
		return opts
	}()
	testReVertxt  = mustCompileRe(`version`, pcre.CASELESS)
	testReVernum  = mustCompileRe(`(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-[.0-9A-Za-z-]+)?`, 0)
	testReProdtxt = mustCompileRe(`productVersion`, pcre.CASELESS)
	testReProdnum = mustCompileRe(`(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)`, 0)
	testVmodDir   = filepath.Join("test", "vmod")
	testVmodFile  = filepath.Join(testVmodDir, "v.mod")
)

func expectError(t *testing.T, err error, msg string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %q", msg)
	}
	if err.Error() != msg {
		t.Errorf("got error %q", err)
	}
}

func expectErrorStart(t *testing.T, err error, msg string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error start %q", msg)
	}
	if !strings.HasPrefix(err.Error(), msg) {
		t.Errorf("got error %q", err)
	}
}

func TestGetNextVersionEmpty(t *testing.T) {
	_, _, err := getNextVersion("", testVmodDir, "next", false)
	expectError(t, err, "updating the changelog was disabled, specify the new version on the command line")
}

func TestGetNextVersionInvalid(t *testing.T) {
	_, _, err := getNextVersion("dummy", testVmodDir, "next", false)
	expectError(t, err, `Invalid version format for input "dummy"`)
}

func TestGetNextVersionSame(t *testing.T) {
	_, _, err := getNextVersion("0.1.0", testVmodDir, "next", false)
	expectError(t, err, "0.1.0 is the current version")
}

func TestGetNextVersion(t *testing.T) {
	tests := []struct {
		input      string
		bumpMajor0 bool
		expected   string
	}{
		{"1.0.0", false, "1.0.0"},
		{"pre", false, "0.1.1-next.0"},
		{"patch", false, "0.1.1"},
		{"minor", false, "0.2.0"},
		{"major", false, "0.2.0"},
		{"major", true, "1.0.0"},
	}
	for _, test := range tests {
		ver, prod, err := getNextVersion(test.input, testVmodDir, "next", test.bumpMajor0)
		if err != nil {
			t.Fatal(err)
		}
		if ver != test.expected || prod != "" {
			t.Errorf("%s: got %q, %q", test.input, ver, prod)
		}
	}
}

func TestComputeNextProduct(t *testing.T) {
	tests := map[string]string{"": "", "1": "2", "26.1": "26.2", "26.4": "27.1", "26.1.5": "26.1.6"}
	for input, expected := range tests {
		if got := computeNextProduct(input); got != expected {
			t.Errorf("%q: got %q", input, got)
		}
	}
}

func TestParseNewVersion(t *testing.T) {
	ver, prod, err := parseNewVersion("version 1.2.3-next.0 (2026-12-16) (product 26.4.1) and 10 lines written")
	if err != nil {
		t.Fatal(err)
	}
	if ver != "1.2.3-next.0" || prod != "26.4.1" {
		t.Errorf("got %q, %q", ver, prod)
	}
	_, _, err = parseNewVersion("unexpected")
	expectError(t, err, `unexpected output of newchanges: "unexpected"`)
}

func updateTestVersion(file string, ver string, required bool) error {
	return updateVersion(file, testReVertxt, testReVernum, testReProdtxt, testReProdnum,
		ver, "", required, testOpts)
}

func TestUpdateVersionExists(t *testing.T) {
	if err := updateTestVersion(testVmodFile, "1.0.0", true); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateVersionSame(t *testing.T) {
	err := updateTestVersion(testVmodFile, "0.1.0", true)
	if strings.Contains(err.Error(), "..") {
		expectErrorStart(t, err, `version 0.1.0 already exists in "`)
	} else {
		expectError(t, err, `version 0.1.0 already exists in "`+testVmodFile+`"`)
	}
}

func TestUpdateVersionOtherFile(t *testing.T) {
	if err := updateTestVersion(filepath.Join("test", "package.json"), "1.0.0", true); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateVersionNotExist(t *testing.T) {
	err := updateTestVersion("LICENSE", "1.0.0", true)
	if strings.Contains(err.Error(), "..") {
		expectErrorStart(t, err, `version not found in "`)
	} else {
		expectError(t, err, `version not found in "LICENSE"`)
	}
}

func TestUpdateVersionNotExistButNotRequired(t *testing.T) {
	if err := updateTestVersion("LICENSE", "1.0.0", false); err != nil {
		t.Fatal(err)
	}
}

func TestUpdateVersionWrite(t *testing.T) {
	file := filepath.Join(t.TempDir(), "version.txt")
	writeFile(t, file, "name\r\nversion: 1.0.0\r\nproductVersion: 26.1.1\nVERSION 1.0.0\n")
	opts := defaultOpts()
	err := updateVersion(file, testReVertxt, testReVernum, testReProdtxt, testReProdnum,
		"1.1.0", "26.1.2", true, opts)
	if err != nil {
		t.Fatal(err)
	}
	expected := "name\nversion: 1.1.0\nproductVersion: 26.1.2\nVERSION 1.0.0\n"
	if got := readFile(t, file); got != expected {
		t.Errorf("got %q", got)
	}
}

func TestRegexReplace(t *testing.T) {
	re := mustCompileRe(`\d+`, 0)
	defer re.free()
	if got, err := re.replace("a1b22c", "3"); err != nil || got != "a3b3c" {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := re.replace("abc", "3"); !errors.Is(err, errNoMatch) {
		t.Errorf("got %v", err)
	}
	if _, err := re.replace("a3b3", "3"); !errors.Is(err, errNoReplace) {
		t.Errorf("got %v", err)
	}
}
