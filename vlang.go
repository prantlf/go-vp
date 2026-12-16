package main

import (
	"errors"
	"fmt"
	"os"

	osutil "github.com/prantlf/go-osutil"
)

// manifest contains the fields of a V module manifest (v.mod) used by vp.
type manifest struct {
	name         string
	version      string
	dependencies []string
}

func findManifest() (string, string, error) {
	if dir, file, ok := osutil.FindFile("v.mod"); ok {
		return dir, file, nil
	}
	return "", "", errors.New("v.mod not found")
}

func getManifest() (string, string, *manifest, error) {
	vmodDir, vmodName, err := findManifest()
	if err != nil {
		return "", "", nil, err
	}
	m, err := readManifest(vmodName)
	if err != nil {
		return "", "", nil, err
	}
	return vmodDir, vmodName, m, nil
}

func readManifest(vmodFile string) (*manifest, error) {
	d.Log(`reading manifest "%s"`, d.Rwd(vmodFile))
	contents, err := os.ReadFile(vmodFile)
	if err != nil {
		return nil, err
	}
	m, err := parseManifest(string(contents))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", vmodFile, err)
	}
	return m, nil
}

// parseManifest parses the V module manifest syntax:
//
//	Module {
//		name: 'name'
//		version: '0.0.1'
//		dependencies: ['dep1', 'dep2']
//	}
func parseManifest(s string) (*manifest, error) {
	p := &vmodParser{s: s}
	if ident := p.ident(); ident != "Module" {
		return nil, p.fail(`expected "Module"`)
	}
	if !p.punct('{') {
		return nil, p.fail(`expected "{"`)
	}
	m := &manifest{}
	for {
		if p.punct('}') {
			break
		}
		key := p.ident()
		if key == "" {
			return nil, p.fail("expected a field name")
		}
		if !p.punct(':') {
			return nil, p.fail(`expected ":"`)
		}
		if p.punct('[') {
			var items []string
			for !p.punct(']') {
				item, err := p.str()
				if err != nil {
					return nil, err
				}
				items = append(items, item)
				p.punct(',')
			}
			if key == "dependencies" {
				m.dependencies = items
			}
		} else {
			val, err := p.str()
			if err != nil {
				return nil, err
			}
			switch key {
			case "name":
				m.name = val
			case "version":
				m.version = val
			}
		}
		p.punct(',')
	}
	return m, nil
}

type vmodParser struct {
	s   string
	pos int
}

func (p *vmodParser) fail(msg string) error {
	line := 1
	for _, c := range p.s[:p.pos] {
		if c == '\n' {
			line++
		}
	}
	return fmt.Errorf("invalid manifest: %s on line %d", msg, line)
}

func (p *vmodParser) skipSpace() {
	for p.pos < len(p.s) {
		switch c := p.s[p.pos]; {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			p.pos++
		case c == '/' && p.pos+1 < len(p.s) && p.s[p.pos+1] == '/':
			for p.pos < len(p.s) && p.s[p.pos] != '\n' {
				p.pos++
			}
		default:
			return
		}
	}
}

func (p *vmodParser) punct(c byte) bool {
	p.skipSpace()
	if p.pos < len(p.s) && p.s[p.pos] == c {
		p.pos++
		return true
	}
	return false
}

func (p *vmodParser) ident() string {
	p.skipSpace()
	start := p.pos
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		if c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' ||
			p.pos > start && c >= '0' && c <= '9' {
			p.pos++
		} else {
			break
		}
	}
	return p.s[start:p.pos]
}

func (p *vmodParser) str() (string, error) {
	p.skipSpace()
	if p.pos >= len(p.s) || p.s[p.pos] != '\'' && p.s[p.pos] != '"' {
		return "", p.fail("expected a string")
	}
	quote := p.s[p.pos]
	p.pos++
	var b []byte
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		p.pos++
		switch {
		case c == quote:
			return string(b), nil
		case c == '\\' && p.pos < len(p.s):
			b = append(b, p.s[p.pos])
			p.pos++
		default:
			b = append(b, c)
		}
	}
	return "", p.fail("unterminated string")
}
