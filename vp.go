package main

import (
	"errors"
	"fmt"

	cargs "github.com/prantlf/go-cargs"
	cli "github.com/prantlf/go-cli"
)

const version = "1.0.1"

const usage = `Helps with development, installation and maintenance of VPM, NPM and Cargo packages.

Usage: vp [options] <command> [parameters]

Commands:
  init          generate a config file with defaults
  ls|list       list modules installed in ~/.vmodules or ./modules
  link          link the current module to the global ~./vmodules directory
  unlink        remove the current module link from the global ~./vmodules
  version       prepare the current module for publishing a new version
                (update changelog, bump version, commit and tag the change)
  publish       publish a new version prepared earlier by ` + "`vp version`" + `
                (push the change and tag, create a github release)
  release       perform both ` + "`vp version`" + ` and ` + "`vp publish`" + `

Options and parameters for list:
  -g|--global   inspect contents of ~./vmodules (default is ./[src/]modules)
  [<pkg names>] names of the package to print its version

Parameters for link and unlink:
  [<pkg name>]  name of the package if guessing is not reliable

Options for link and unlink:
  -f|--force    proceed even if the guessed package name was not reliable

Parameters for version and publish:
  [<version>]   version if the changelog update is disabled (also major,
                minor, patch or pre to bump the current version)

Options for version, publish and release:
  --no-changes        do not update the changelog
  --no-bump           do not bump the version in the package manifest
  --no-vlang          do not version and publish using v and v.mod
  --no-node           do not version and publish using npm and package.json
  --no-rust           do not version and publish using rust and Cargo.toml
  --no-golang         do not version and publish using go and go.mod
  --no-commit         do not commit the changes during publishing
  --no-commit-skip-ci do not add [skip ci] to the commit with the changes
  --no-tag            do not tag the commit during publishing
  --no-tag-skip-ci    do not add [skip ci] to the commit with the tag
  --no-push           do not push the commit and tag during publishing
  --no-push-skip-ci   do not add -o ci.skip to the push with the changes
  --no-release        do not create a new github release
  --no-archives       do not upload platform archives automatically as assets
  --no-failure        do not fail in case of no version change or release
  --no-verify         append --no-verify to commit and push
  --no-npm-auth       do not require npm token and write it to .npmrc
  --nc-args <args>    extra arguments for newchanges, enclosed in quotes
  --pre-release       publish a pre-release, not a stable release
  --pre-id <id>       first pre-release identifier (default: "next")
  -0|--bump-major-0   bump the major version also if it is 0
  -U|--no-bump-product do not bump the product version (YY.Q.NNN)
  -t|--tag-prefix <prefix> expect git tags prefixed (default: "v")
  -n|--name <name>    override the package name from the project manifest
  -a|--assets <file>  files to upload as extra assets to the github release
  -b|--bump-files <file> extra files in which to bump the version
  -y|--yes            answer the push and release confirmations with "yes"
  -d|--dry-run        only print what would be done without doing it
  -v|--verbose        print the new changes on the console too

Common options:
  -c|--config <name>  file name of path of the config file
  -V|--version        print the version of the executable and exits
  -h|--help           print the usage information and exits

Examples:
  $ vp link prantlf.cargs -f
  $ vp unlink
  $ vp publish -v`

type Opts struct {
	Config         string   `json:"-" ini:"-" yaml:"-"`
	Global         bool     `json:"global" ini:"global" yaml:"global"`
	Force          bool     `json:"force" ini:"force" yaml:"force"`
	Changes        bool     `json:"changes" ini:"changes" yaml:"changes"`
	Bump           bool     `json:"bump" ini:"bump" yaml:"bump"`
	Vlang          bool     `json:"vlang" ini:"vlang" yaml:"vlang"`
	Node           bool     `json:"node" ini:"node" yaml:"node"`
	Rust           bool     `json:"rust" ini:"rust" yaml:"rust"`
	Golang         bool     `json:"golang" ini:"golang" yaml:"golang"`
	Commit         *bool    `json:"commit,omitempty" ini:"commit" yaml:"commit,omitempty"`
	CommitSkipCi   bool     `json:"commit_skip_ci" ini:"commit_skip_ci" yaml:"commit_skip_ci"`
	Tag            *bool    `json:"tag,omitempty" ini:"tag" yaml:"tag,omitempty"`
	TagSkipCi      bool     `json:"tag_skip_ci" ini:"tag_skip_ci" yaml:"tag_skip_ci"`
	Push           bool     `json:"push" ini:"push" yaml:"push"`
	PushSkipCi     bool     `json:"push_skip_ci" ini:"push_skip_ci" yaml:"push_skip_ci"`
	Release        bool     `json:"release" ini:"release" yaml:"release"`
	Archives       bool     `json:"archives" ini:"archives" yaml:"archives"`
	Failure        bool     `json:"failure" ini:"failure" yaml:"failure"`
	Verify         bool     `json:"verify" ini:"verify" yaml:"verify"`
	NpmAuth        bool     `json:"npm_auth" ini:"npm_auth" yaml:"npm_auth"`
	NcArgs         string   `json:"nc-args" ini:"nc-args" yaml:"nc-args"`
	BumpMajor0     bool     `json:"bump-major-0" ini:"bump-major-0" yaml:"bump-major-0"`
	BumpProduct    bool     `json:"bump-product" ini:"bump-product" yaml:"bump-product"`
	PreRelease     bool     `json:"pre-release" ini:"pre-release" yaml:"pre-release"`
	PreID          string   `json:"pre-id" ini:"pre-id" yaml:"pre-id"`
	TagPrefix      string   `json:"tag-prefix" ini:"tag-prefix" yaml:"tag-prefix"`
	Name           string   `json:"name" ini:"name" yaml:"name"`
	Assets         []string `json:"assets" ini:"assets" yaml:"assets"`
	BumpFiles      []string `json:"bump-files" ini:"bump-files" yaml:"bump-files" split:""`
	Yes            bool     `json:"yes" ini:"yes" yaml:"yes"`
	DryRun         bool     `json:"dry-run" ini:"dry-run" yaml:"dry-run"`
	Verbose        bool     `json:"verbose" ini:"verbose" yaml:"verbose"`
	VersionDetect  string   `json:"version-detect" ini:"version-detect" yaml:"version-detect"`
	VersionReplace string   `json:"version-replace" ini:"version-replace" yaml:"version-replace"`
	ProductDetect  string   `json:"product-detect" ini:"product-detect" yaml:"product-detect"`
	ProductReplace string   `json:"product-replace" ini:"product-replace" yaml:"product-replace"`
	GhToken        string   `json:"gh-token" ini:"gh-token" yaml:"gh-token"`
	NpmToken       string   `json:"npm-token" ini:"npm-token" yaml:"npm-token"`
}

func defaultOpts() *Opts {
	return &Opts{
		Changes:        true,
		Bump:           true,
		BumpProduct:    true,
		Vlang:          true,
		Node:           true,
		Rust:           true,
		Golang:         true,
		CommitSkipCi:   true,
		TagSkipCi:      true,
		Push:           true,
		PushSkipCi:     true,
		Release:        true,
		Archives:       true,
		Failure:        true,
		Verify:         true,
		NpmAuth:        true,
		PreID:          "next",
		TagPrefix:      "v",
		VersionDetect:  `version`,
		VersionReplace: `(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-[.0-9A-Za-z-]+)?`,
		ProductDetect:  `productVersion`,
		ProductReplace: `(0|[1-9]\d*)\.(0|[1-9]\d*)(?:\.(0|[1-9]\d*))?`,
	}
}

func main() {
	cli.RunWithOpts(&cli.Cli{
		Input:     cargs.Input{Version: version, OptionsAnywhere: true},
		Usage:     usage,
		CfgOpt:    "c",
		CfgGenArg: "init",
		CfgFile:   ".vp",
		Env:       cli.EnvBoth,
	}, defaultOpts(), body)
}

// boolOr returns the value of an optional flag or def, if it wasn't set.
func boolOr(val *bool, def bool) bool {
	if val != nil {
		return *val
	}
	return def
}

func body(opts *Opts, args []string) error {
	if len(args) == 0 {
		return errors.New("Command is missing.")
	}

	command := args[0]
	firstArg := ""
	var restArgs []string
	if len(args) > 1 {
		firstArg = args[1]
		restArgs = args[1:]
	}

	switch command {
	case "ls", "list":
		if opts.Global {
			return listGlobal(restArgs)
		}
		return list(restArgs)
	case "link":
		linkPath, moduleDir, err := getLink(firstArg, opts.Force)
		if err != nil {
			return err
		}
		return link(linkPath, moduleDir, opts.Force)
	case "unlink":
		linkPath, moduleDir, err := getLink(firstArg, opts.Force)
		if err != nil {
			return err
		}
		return unlink(linkPath, moduleDir, opts.Force)
	case "version":
		_, _, _, err := createVersion(firstArg, boolOr(opts.Commit, true), boolOr(opts.Tag, true), opts)
		return err
	case "publish":
		return publish(boolOr(opts.Commit, false), boolOr(opts.Tag, false), opts)
	case "release":
		return versionAndPublish(firstArg, boolOr(opts.Commit, true), boolOr(opts.Tag, true), opts)
	default:
		return fmt.Errorf("Command \"%s\" is invalid.", command)
	}
}
