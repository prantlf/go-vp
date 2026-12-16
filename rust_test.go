package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, file string, contents string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, file string) string {
	t.Helper()
	contents, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(contents)
}

func TestFindCargo(t *testing.T) {
	t.Chdir("scripts")
	cwd := realWd(t)
	dir, name, err := findCargo()
	if err != nil {
		t.Fatal(err)
	}
	if dir != cwd || name != filepath.Join(cwd, "Cargo.toml") {
		t.Errorf("got %q, %q", dir, name)
	}
}

func TestReadCargo(t *testing.T) {
	cargo, err := readCargo(filepath.Join("scripts", "Cargo.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if cargo.Package.Name != "cargo" {
		t.Errorf("got %q", cargo.Package.Name)
	}
}

func TestSetCargoVersion(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "Cargo.toml"), `[package]
name = "pkg"
version = "1.0.0"
product-version = "26.1"
`)
	writeFile(t, filepath.Join(dir, "Cargo.lock"), `[[package]]
name = "dep"
version = "2.0.0"

[[package]]
name = "pkg"
version = "1.0.0"
`)
	if err := setCargoVersion("1.1.0", "26.2", dir, defaultOpts()); err != nil {
		t.Fatal(err)
	}
	expCargo := `[package]
name = "pkg"
version = "1.1.0"
product-version = "26.2"
`
	if got := readFile(t, filepath.Join(dir, "Cargo.toml")); got != expCargo {
		t.Errorf("Cargo.toml:\n%s", got)
	}
	expLock := `[[package]]
name = "dep"
version = "2.0.0"

[[package]]
name = "pkg"
version = "1.1.0"
`
	if got := readFile(t, filepath.Join(dir, "Cargo.lock")); got != expLock {
		t.Errorf("Cargo.lock:\n%s", got)
	}
}
