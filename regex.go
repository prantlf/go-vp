package main

import (
	"errors"
	"strings"

	pcre "github.com/GRbit/go-pcre/v2"
)

// errNoMatch is returned by replace if the pattern didn't match.
var errNoMatch = errors.New("no match")

// errNoReplace is returned by replace if the replacement didn't change
// anything, because the matched text was the same as the replacement.
var errNoReplace = errors.New("no replace")

// regex wraps a compiled PCRE pattern with a reusable matcher.
type regex struct {
	re pcre.Regexp
	m  *pcre.Matcher
}

func compileRe(pattern string, flags int) (*regex, error) {
	re, err := pcre.Compile(pattern, flags)
	if err != nil {
		return nil, err
	}
	return &regex{re: re, m: re.NewMatcherString("", 0)}, nil
}

func mustCompileRe(pattern string, flags int) *regex {
	r, err := compileRe(pattern, flags)
	if err != nil {
		panic(err)
	}
	return r
}

func (r *regex) free() {
	if r != nil {
		r.m.Free()
		r.re.Free()
	}
}

// contains checks if the pattern matches anywhere in s. An empty s never
// matches.
func (r *regex) contains(s string) (bool, error) {
	if s == "" {
		return false, nil
	}
	if r.m.MatchStringWFlags(s, 0) {
		return true, nil
	}
	return false, r.m.Error
}

// groupText matches the pattern in s and returns the text of the group
// with the index i. If the pattern didn't match or the group didn't
// participate in the match, false is returned as the second value.
func (r *regex) groupText(s string, i int) (string, bool) {
	if !r.m.MatchStringWFlags(s, 0) || i > r.m.Groups || !r.m.Present(i) {
		return "", false
	}
	return r.m.GroupString(i), true
}

// replace replaces all matches of the pattern in s with the string with.
// It returns errNoMatch if the pattern didn't match and errNoReplace if
// all matches were already equal to with.
func (r *regex) replace(s string, with string) (string, error) {
	matches := r.re.FindAllIndex([]byte(s), 0)
	if len(matches) == 0 {
		return "", errNoMatch
	}
	var b strings.Builder
	b.Grow(len(s) + len(with))
	replaced := false
	last := 0
	for _, match := range matches {
		start, end := match[0], match[1]
		if !replaced && s[start:end] != with {
			replaced = true
		}
		b.WriteString(s[last:start])
		b.WriteString(with)
		last = end
	}
	if !replaced {
		return "", errNoReplace
	}
	b.WriteString(s[last:])
	return b.String(), nil
}
