package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type module struct {
	name    string
	version string
	path    string
	deps    []string
	direct  bool
}

func list(names []string) error {
	scope, _, vmodDir, m, err := analyseModule(true)
	if err != nil {
		return err
	}
	mdir := filepath.Join(vmodDir, "modules")
	d.Log(`check modules at "%s"`, d.Rwd(mdir))
	if !fileExists(mdir) {
		mdir = filepath.Join(vmodDir, "src", "modules")
		d.Log(`check modules at "%s"`, d.Rwd(mdir))
	}

	gmdir, err := getGlobalMdir()
	if err != nil {
		return err
	}
	listed := make([]*module, 0, len(names))
	if fileExists(mdir) {
		if err := listModules("", mdir, names, &listed); err != nil {
			return err
		}
		if deps := getMissingDeps(m.dependencies, listed); len(deps) > 0 {
			if err := listModules("", gmdir, deps, &listed); err != nil {
				return err
			}
		}
	} else if len(m.dependencies) > 0 {
		for _, name := range names {
			if !slices.Contains(m.dependencies, name) {
				return fmt.Errorf(`"%s" not found`, name)
			}
		}
		if err := listModules("", gmdir, getDepNames(m.dependencies), &listed); err != nil {
			return err
		}
	} else if len(names) > 0 {
		return fmt.Errorf(`"%s" not found`, names[0])
	}
	if err := expandModules(gmdir, &listed); err != nil {
		return err
	}

	name := m.name
	if scope != "" {
		name = scope + "." + m.name
	}
	if m.version != "" {
		name += "@" + m.version
	}
	return printModules(name, listed)
}

func listGlobal(names []string) error {
	mdir, err := getGlobalMdir()
	if err != nil {
		return err
	}

	listed := make([]*module, 0, len(names))
	if fileExists(mdir) {
		if err := listModules("", mdir, names, &listed); err != nil {
			return err
		}
	} else if len(names) > 0 {
		return fmt.Errorf(`"%s" not found`, names[0])
	}
	if err := expandModules(mdir, &listed); err != nil {
		return err
	}

	return printModules("global", listed)
}

func listModules(scope string, mdir string, names []string, listed *[]*module) error {
	d.Log(`list children of "%s"`, d.Rwd(mdir))
	entries, err := os.ReadDir(mdir)
	if err != nil {
		return err
	}

	scopesOrNames := names
	if len(names) > 0 {
		if scope != "" {
			scopesOrNames = getOnlyNames(names, scope)
		} else {
			scopesOrNames = getScopesAndNames(names)
		}
	}

	for _, entry := range entries {
		dir := entry.Name()
		sdir := filepath.Join(mdir, dir)
		if isDir(sdir) && isModule(dir) && (len(names) == 0 || slices.Contains(scopesOrNames, dir)) {
			if err := collectModule(scope, dir, sdir, names, listed); err != nil {
				return err
			}
		} else {
			d.Log(`ignore "%s"`, dir)
		}
	}

	if scope == "" {
		for _, name := range names {
			if getModule(*listed, name) == nil {
				return fmt.Errorf(`"%s" not found`, name)
			}
		}
	}
	return nil
}

func expandModules(mdir string, listed *[]*module) error {
	// Modules appended during the iteration are expanded too.
	for i := 0; i < len(*listed); i++ {
		for _, dep := range (*listed)[i].deps {
			name := getDepName(dep)
			if getModule(*listed, name) == nil {
				if err := probeModule(name, mdir, listed); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func probeModule(name string, dir string, listed *[]*module) error {
	mdir := getModulePath(dir, name)
	if !isDir(mdir) {
		return fmt.Errorf(`missing "%s"`, mdir)
	}
	vmodName := filepath.Join(mdir, "v.mod")
	if !fileExists(vmodName) {
		return fmt.Errorf(`missing "v.mod" in "%s"`, mdir)
	}
	return addModule(name, mdir, vmodName, listed, false)
}

func collectModule(scope string, name string, dir string, names []string, listed *[]*module) error {
	vmodName := filepath.Join(dir, "v.mod")
	if !fileExists(vmodName) {
		d.Log(`missing "v.mod" in "%s"`, d.Rwd(dir))
		return listModules(name, dir, names, listed)
	}

	fullName := name
	if scope != "" {
		fullName = scope + "." + name
	}
	return addModule(fullName, dir, vmodName, listed, true)
}

func addModule(name string, dir string, vmodName string, listed *[]*module, direct bool) error {
	m, err := readManifest(vmodName)
	if err != nil {
		return err
	}
	path := dir
	if isLink(dir) {
		if path, err = resolveLink(dir); err != nil {
			return err
		}
	}
	*listed = append(*listed, &module{name, m.version, path, m.dependencies, direct})
	return nil
}

func getGlobalMdir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	mdir := filepath.Join(home, ".vmodules")
	d.Log(`global modules at "%s"`, d.Rwd(mdir))
	return mdir, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isLink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink != 0
}

func isModule(dir string) bool {
	return !(strings.HasPrefix(dir, ".") || dir == "cache" || dir == "vlib")
}

func getModule(listed []*module, name string) *module {
	for _, mod := range listed {
		if mod.name == name {
			return mod
		}
	}
	return nil
}

func getScopesAndNames(names []string) []string {
	scopes := make([]string, len(names))
	for i, name := range names {
		if dot := strings.IndexByte(name, '.'); dot > 0 {
			scopes[i] = name[:dot]
		} else {
			scopes[i] = name
		}
	}
	return scopes
}

func getOnlyNames(names []string, scope string) []string {
	onlyNames := make([]string, 0, len(names))
	for _, name := range names {
		dot := strings.IndexByte(name, '.')
		if scope != "" {
			if dot > 0 && scope == name[:dot] {
				onlyNames = append(onlyNames, name[dot+1:])
			}
		} else if dot < 0 {
			onlyNames = append(onlyNames, name)
		}
	}
	return onlyNames
}

func getDepNames(deps []string) []string {
	names := make([]string, len(deps))
	for i, name := range deps {
		names[i] = getDepName(name)
	}
	return names
}

func getDepName(name string) string {
	if at := strings.IndexByte(name, '@'); at > 0 {
		return name[:at]
	}
	return name
}

func getMissingDeps(deps []string, listed []*module) []string {
	names := make([]string, 0, len(deps))
	for _, dep := range deps {
		if name := getDepName(dep); getModule(listed, name) == nil {
			names = append(names, name)
		}
	}
	return names
}

func getModulePath(dir string, name string) string {
	if dot := strings.IndexByte(name, '.'); dot > 0 {
		return filepath.Join(dir, name[:dot], name[dot+1:])
	}
	return filepath.Join(dir, name)
}

func printModules(name string, listed []*module) error {
	fmt.Println(name)
	if len(listed) == 0 {
		fmt.Println("└─ (empty)")
		return nil
	}
	last := len(listed)
	for last > 0 {
		last--
		if listed[last].direct {
			break
		}
	}
	for i, mod := range listed {
		if !mod.direct {
			continue
		}
		prefix, indent := "└─ ", "   "
		if i < last {
			prefix, indent = "├─ ", "│  "
		}
		printLine(prefix, mod)
		if len(mod.deps) > 0 {
			if err := printDeps(mod, listed, indent); err != nil {
				return err
			}
		}
	}
	return nil
}

func printDeps(mod *module, listed []*module, indent string) error {
	for i, dep := range mod.deps {
		name := getDepName(dep)
		depmod := getModule(listed, name)
		if depmod == nil {
			return fmt.Errorf(`module "%s" not found`, name)
		}
		prefix := "└─ "
		if i < len(mod.deps)-1 {
			prefix = "├─ "
		}
		printLine(indent+prefix, depmod)
	}
	return nil
}

func printLine(prefix string, mod *module) {
	line := prefix + mod.name
	if mod.version != "" {
		line += "@" + mod.version
	}
	fmt.Println(line + ` "` + mod.path + `"`)
}
