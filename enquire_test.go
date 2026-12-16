package main

import (
	"os"
	"path/filepath"
	"testing"
)

func realWd(t *testing.T) string {
	t.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if cwd, err = filepath.EvalSymlinks(cwd); err != nil {
		t.Fatal(err)
	}
	return cwd
}

func TestFindPackageFileGolang(t *testing.T) {
	cwd := realWd(t)
	vlang, node, rust, golang, modDir := findPackageFile(defaultOpts())
	if vlang || node || rust || !golang || modDir != cwd {
		t.Errorf("got %v, %v, %v, %v, %q", vlang, node, rust, golang, modDir)
	}
}

func TestFindPackageFileVlang(t *testing.T) {
	t.Chdir(filepath.Join("test", "vmod"))
	cwd := realWd(t)
	vlang, node, rust, golang, modDir := findPackageFile(defaultOpts())
	if !vlang || node || rust || golang || modDir != cwd {
		t.Errorf("got %v, %v, %v, %v, %q", vlang, node, rust, golang, modDir)
	}
}

func TestGetCurrentVersion(t *testing.T) {
	tests := []struct{ dir, ver string }{
		{filepath.Join("test", "vmod"), "0.1.0"},
		{"test", "0.0.1"},
		{"scripts", "0.1.0"},
		{".github", ""},
	}
	for _, test := range tests {
		ver, prod, err := getCurrentVersion(test.dir)
		if err != nil {
			t.Fatal(err)
		}
		if ver != test.ver || prod != "" {
			t.Errorf("%s: got %q, %q", test.dir, ver, prod)
		}
	}
}

func TestGetName(t *testing.T) {
	noVlang := defaultOpts()
	noVlang.Vlang = false
	onlyRust := defaultOpts()
	onlyRust.Vlang, onlyRust.Node, onlyRust.Golang = false, false, false
	onlyGolang := defaultOpts()
	onlyGolang.Vlang, onlyGolang.Node, onlyGolang.Rust = false, false, false
	named := defaultOpts()
	named.Name = "vpalt"
	tests := []struct {
		dir  string
		opts *Opts
		name string
	}{
		{".", named, "vpalt"},
		{filepath.Join("test", "vmod"), defaultOpts(), "vp"},
		{"test", noVlang, "package"},
		{"scripts", onlyRust, "cargo"},
		{".github", onlyGolang, "gomod"},
		{".", defaultOpts(), "go-vp"},
	}
	for _, test := range tests {
		t.Run(test.dir+"/"+test.name, func(t *testing.T) {
			t.Chdir(test.dir)
			name, err := getName(test.opts)
			if err != nil {
				t.Fatal(err)
			}
			if name != test.name {
				t.Errorf("got %q", name)
			}
		})
	}
}
