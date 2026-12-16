package main

import (
	"path/filepath"
	"testing"
)

func TestFindPackage(t *testing.T) {
	t.Chdir("test")
	cwd := realWd(t)
	dir, name, err := findPackage()
	if err != nil {
		t.Fatal(err)
	}
	if dir != cwd || name != filepath.Join(cwd, "package.json") {
		t.Errorf("got %q, %q", dir, name)
	}
}

func TestReadJSON(t *testing.T) {
	pkg, _, err := readJSON(filepath.Join("test", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	if name, _, _ := pkg.getString("name"); name != "package" {
		t.Errorf("got %q", name)
	}
}

func TestSetPackageVersion(t *testing.T) {
	dir := t.TempDir()
	pkg := `{
  "name": "pkg",
  "version": "1.0.0",
  "private": true,
  "files": [],
  "scripts": {
    "test": "a && b <c>"
  },
  "n": 1.50
}
`
	lck := `{
  "name": "pkg",
  "version": "1.0.0",
  "lockfileVersion": 3,
  "packages": {
    "": {
      "name": "pkg",
      "version": "1.0.0"
    }
  }
}
`
	writeFile(t, filepath.Join(dir, "package.json"), pkg)
	writeFile(t, filepath.Join(dir, "package-lock.json"), lck)
	if err := setPackageVersion("1.1.0", "26.1", dir, defaultOpts()); err != nil {
		t.Fatal(err)
	}
	expPkg := `{
  "name": "pkg",
  "version": "1.1.0",
  "private": true,
  "files": [],
  "scripts": {
    "test": "a && b <c>"
  },
  "n": 1.50,
  "productVersion": "26.1"
}
`
	if got := readFile(t, filepath.Join(dir, "package.json")); got != expPkg {
		t.Errorf("package.json:\n%s", got)
	}
	expLck := `{
  "name": "pkg",
  "version": "1.1.0",
  "lockfileVersion": 3,
  "packages": {
    "": {
      "name": "pkg",
      "version": "1.1.0"
    }
  }
}
`
	if got := readFile(t, filepath.Join(dir, "package-lock.json")); got != expLck {
		t.Errorf("package-lock.json:\n%s", got)
	}
}
