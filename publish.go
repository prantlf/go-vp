package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	github "github.com/prantlf/go-github"
	osutil "github.com/prantlf/go-osutil"
	strutil "github.com/prantlf/go-strutil"
)

func publish(commit bool, tag bool, opts *Opts) error {
	var ver, prod, log string
	var err error
	if opts.Release {
		if ver, prod, log, err = getLastVersion(opts); err != nil {
			return err
		}
	} else {
		_, _, _, _, vmodDir := findPackageFile(opts)
		if vmodDir == "" {
			return errors.New(errNoManifest)
		}
		if ver, prod, err = getCurrentVersion(vmodDir); err != nil {
			return err
		}
	}
	if ver != "" {
		if commit {
			if err := doCommit(ver, prod, commit, tag, opts); err != nil {
				return err
			}
		}
		return doPublish(ver, prod, log, opts)
	}
	return nil
}

func getLastVersion(opts *Opts) (string, string, string, error) {
	out, err := osutil.ExecuteOpt(`newchanges -iv -t "`+opts.TagPrefix+`" `+opts.NcArgs, trimTrailing)
	if err != nil {
		return "", "", "", err
	}
	log := strutil.UntilOneButLastLineNotEmpty(out)
	line := strutil.LastLineNotEmpty(out)
	if opts.Verbose {
		fmt.Println(out)
	} else {
		fmt.Println(line)
	}
	if strings.HasPrefix(line, "no ") {
		return "", "", "", fail("version not found", opts)
	}
	ver, prod, err := parseNewVersion(line)
	if err != nil {
		return "", "", "", err
	}
	return ver, prod, log, nil
}

func doPublish(ver string, prod string, log string, opts *Opts) error {
	if opts.Node {
		if err := publishPackage(ver, opts); err != nil {
			return err
		}
	}

	var repoPath, repoURL, ghToken string
	if opts.Release {
		gitPath, err := github.FindGit()
		if err != nil {
			return err
		}
		if repoURL, err = github.GetRepoURL(gitPath); err != nil {
			return err
		}
		if repoPath, err = github.CutRepoPath(repoURL); err != nil {
			return err
		}
		if github.IsGitHub(repoURL) {
			ghToken = opts.GhToken
			if ghToken == "" {
				if ghToken, err = github.GetGhToken(); err != nil {
					return err
				}
			}
			released, err := wasReleased(repoPath, ghToken, ver, opts.TagPrefix)
			if err != nil {
				return err
			}
			if released {
				return fail("version "+ver+" has been already released", opts)
			}
		}
	}

	mode := dryRunSuffix(opts)

	if opts.Push {
		confirmed := opts.Yes
		if !confirmed {
			var err error
			if confirmed, err = confirm("push version " + ver + mode); err != nil {
				return err
			}
		}
		if confirmed {
			if !opts.DryRun {
				noVerify := ""
				if !opts.Verify {
					noVerify = " --no-verify"
				}
				pushSkipCi, err := skipCiFor(opts.PushSkipCi, &repoURL, github.IsGitLab, " -o ci.skip")
				if err != nil {
					return err
				}
				out, err := osutil.Execute(`git push --atomic` + noVerify + pushSkipCi + ` origin HEAD "` +
					opts.TagPrefix + ver + `"`)
				if err != nil {
					return err
				}
				d.LogStr(out)
				fmt.Fprintln(os.Stderr)
			}
			fmt.Printf("pushed version %s%s\n", ver, mode)
		}
	}

	if opts.Release {
		if repoURL == "" {
			var err error
			if repoURL, err = findGitURL(); err != nil {
				return err
			}
		}
		if github.IsGitHub(repoURL) {
			archives, err := collectAssets(opts)
			if err != nil {
				return err
			}
			suffix := ""
			if len(archives) > 0 {
				suffix = " with " + strings.Join(archives, ", ")
			}
			label := ver
			if prod != "" {
				label = prod + " (" + ver + ")"
			}
			confirmed := opts.Yes
			if !confirmed {
				if confirmed, err = confirm("release version " + label + suffix + mode); err != nil {
					return err
				}
			}
			if confirmed {
				if !opts.DryRun {
					if err := postRelease(repoPath, ghToken, label, opts.TagPrefix, log, archives); err != nil {
						return err
					}
				}
				if !opts.Yes {
					suffix = ""
				}
				fmt.Printf("released version %s%s%s\n", label, suffix, mode)
			}
		}
	}
	return nil
}

func wasReleased(repo string, token string, ver string, tagPrefix string) (bool, error) {
	release, err := github.GetRelease(repo, token, tagPrefix+ver)
	if err != nil {
		return false, err
	}
	return release != "", nil
}

func postRelease(repo string, token string, ver string, tagPrefix string, log string, assets []string) error {
	body, err := github.CreateRelease(repo, token, tagPrefix+ver, ver, log)
	if err != nil {
		return err
	}
	var release struct {
		ID *int `json:"id"`
	}
	if err := json.Unmarshal([]byte(body), &release); err != nil {
		return err
	}
	if release.ID == nil {
		return errors.New("the created release has no id")
	}
	for _, asset := range assets {
		data, err := os.ReadFile(asset)
		if err != nil {
			return err
		}
		if _, err := github.UploadAsset(repo, token, *release.ID, asset, data, "application/zip"); err != nil {
			return err
		}
	}
	return nil
}

func collectAssets(opts *Opts) ([]string, error) {
	var archives []string
	if opts.Archives {
		name, err := getName(opts)
		if err != nil {
			return nil, err
		}
		prefix := name + "-"
		d.LogStr("listing files in the current directory")
		entries, err := os.ReadDir(".")
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			file := entry.Name()
			if strings.HasPrefix(file, prefix) && (strings.HasSuffix(file, "-arm64.zip") ||
				strings.HasSuffix(file, "-riscv64.zip") || strings.HasSuffix(file, "-x64.zip")) {
				archives = append(archives, file)
			}
		}
		d.Log("filtered %d archives from %d files", len(archives), len(entries))
	}
	return append(archives, opts.Assets...), nil
}
