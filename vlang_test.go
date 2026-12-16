package main

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestGetManifest(t *testing.T) {
	t.Chdir(filepath.Join("test", "vmod"))
	cwd := realWd(t)
	dir, name, m, err := getManifest()
	if err != nil {
		t.Fatal(err)
	}
	if dir != cwd || name != filepath.Join(cwd, "v.mod") {
		t.Errorf("got %q, %q", dir, name)
	}
	if m.name != "vp" || m.version != "0.1.0" || len(m.dependencies) != 9 ||
		m.dependencies[8] != "prantlf.strutil" {
		t.Errorf("got %+v", m)
	}
}

func TestParseManifest(t *testing.T) {
	m, err := parseManifest(`Module {
	// comment
	name: "a\'b",
	version: '1.0.0',
	dependencies: ['x', "y",],
	unknown: 'z'
}`)
	if err != nil {
		t.Fatal(err)
	}
	if m.name != "a'b" || m.version != "1.0.0" || !slices.Equal(m.dependencies, []string{"x", "y"}) {
		t.Errorf("got %+v", m)
	}
}

func TestParseManifestInvalid(t *testing.T) {
	for _, s := range []string{"", "Module", "Module {\n  name 'x'\n}", "Module { name: 'x"} {
		if _, err := parseManifest(s); err == nil {
			t.Errorf("no error for %q", s)
		}
	}
}
