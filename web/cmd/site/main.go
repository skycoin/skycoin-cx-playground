// Command site writes the static playground of the repository into a
// directory: the pages from dist, bottle's scripts, the top level examples
// with an index, the opengl, games and cxos example folders, the chat program
// of cxos with its packages from a skywire-cx folder, cx-tui, the files the
// workstation page seeds, and the licence texts. The Makefile adds the wasm programs and
// wasm_exec.js.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/0magnet/bottle"
)

func main() {
	if len(os.Args) != 7 {
		fmt.Fprintln(os.Stderr, "usage: site <repository> <outdir> <skywire-cx> <skycoin-cx-agents, from the repository> <its commit> <commit of the repository>")
		os.Exit(2)
	}
	out, err := filepath.Abs(os.Args[2])
	if err == nil {
		err = os.Chdir(os.Args[1])
	}
	if err == nil {
		err = build(out, os.Args[3])
	}
	if err == nil {
		err = tuiSourcesWrite(os.Args[4], filepath.Join(out, "cx-tui.json"))
	}
	if err == nil {
		err = licencesWrite(out, os.Args[4], os.Args[5], os.Args[6])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func build(out, skywireCX string) error {
	if err := os.CopyFS(out, os.DirFS("dist")); err != nil {
		return err
	}
	scripts := map[string][]byte{
		"jsfs.js":         bottle.JSFS(),
		"fsbridge.js":     bottle.FSBridgeJS(),
		"proc.js":         bottle.ProcJS(),
		"coi-sw.js":       bottle.COISWJS(),
		"coi-register.js": bottle.COIRegisterJS(),
		"vnet.js":         bottle.VNetJS(),
	}
	for name, b := range scripts {
		if err := os.WriteFile(filepath.Join(out, name), b, 0o644); err != nil {
			return err
		}
	}

	ents, err := os.ReadDir("examples")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(out, "examples"), 0o755); err != nil {
		return err
	}
	var names []string
	for _, e := range ents {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".cx") {
			continue
		}
		b, err := os.ReadFile(filepath.Join("examples", e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(out, "examples", e.Name()), b, 0o644); err != nil {
			return err
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	idx, err := json.Marshal(names)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "examples", "index.json"), idx, 0o644); err != nil {
		return err
	}
	for _, folder := range []string{"opengl", "cxos"} {
		if err := exampleFolderCopy(filepath.Join("examples", folder), folder, out); err != nil {
			return err
		}
	}
	if err := skychatServiceCopy(skywireCX, out); err != nil {
		return err
	}
	if err := gamesCopy(out); err != nil {
		return err
	}
	return workstationSeedWrite(filepath.Join(out, "workstation-seed.json"))
}

// licencesWrite writes the licence texts, and into licence.html the commits
// whose source the site was built from. agents is a checkout of
// skycoin-cx-agents at agentsCommit.
func licencesWrite(out, agents, agentsCommit, sourceCommit string) error {
	folder := filepath.Join(out, "licences")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	for name, source := range map[string]string{
		"skycoin-cx-playground.txt":         "LICENSE",
		"agpl-3.0.txt":                      filepath.Join(agents, "LICENSE"),
		"skycoin-cx-agents-third-party.txt": filepath.Join(agents, "THIRD-PARTY-LICENSES.md"),
	} {
		b, err := os.ReadFile(source)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(folder, name), b, 0o644); err != nil {
			return err
		}
	}
	page := filepath.Join(out, "licence.html")
	b, err := os.ReadFile(page)
	if err != nil {
		return err
	}
	text := strings.NewReplacer("SOURCE_COMMIT", sourceCommit, "AGENTS_COMMIT", agentsCommit).Replace(string(b))
	return os.WriteFile(page, []byte(text), 0o644)
}

// tuiSourcesWrite writes the CX files of cx-tui with cx-agent, and the files
// that it reads, as a JSON object of path and text. agents is a checkout of
// skycoin-cx-agents, whose compose.sh puts them together.
func tuiSourcesWrite(agents, out string) error {
	folder, err := os.MkdirTemp("", "cx-tui")
	if err != nil {
		return err
	}
	defer os.RemoveAll(folder) //nolint:errcheck
	compose := exec.Command("sh", filepath.Join(agents, "t0-cxtui-cx.tools", "compose.sh"), "cx-agent", folder)
	if output, err := compose.CombinedOutput(); err != nil {
		return fmt.Errorf("compose.sh: %w\n%s", err, output)
	}
	sources := map[string]string{}
	err = filepath.WalkDir(folder, func(p string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if extension := filepath.Ext(p); entry.Name() == "FILES.txt" || (extension != ".cx" && extension != ".txt") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(folder, p)
		if err != nil {
			return err
		}
		sources[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		return err
	}
	b, err := json.Marshal(sources)
	if err != nil {
		return err
	}
	return os.WriteFile(out, b, 0o644)
}

// skychatServicePackages maps the packages that the chat program of CX OS
// imports to their folders in skycoin/skywire-cx.
var skychatServicePackages = map[string]string{
	"noise":            "dmsg-cx/t0-noise",
	"gob":              "dmsg-cx/t0-gob",
	"hexadecimal":      "dmsg-cx/t0-hexadecimal",
	"yamux":            "dmsg-cx/t0-yamux",
	"json":             "dmsg-cx/t0-json",
	"http":             "dmsg-cx/t0-http",
	"disc":             "dmsg-cx/t1-disc",
	"dmsg":             "dmsg-cx/t1-dmsg",
	"dmsglink":         "dmsg-cx/t2-link",
	"dmsgregistration": "dmsg-cx/t2-registration",
	"skychatmessage":   "cx-skychat/t1-skychatmessage",
	"skychatdirect":    "cx-skychat/t2-skychatdirect",
}

// skychatServiceCopy copies examples/cxosskychatservice to the site, with the
// packages it needs from a checkout of skywire-cx under src.
func skychatServiceCopy(skywireCX, out string) error {
	folder, err := os.MkdirTemp("", "skychatservice")
	if err != nil {
		return err
	}
	defer os.RemoveAll(folder) //nolint:errcheck
	if err := os.CopyFS(folder, os.DirFS(filepath.Join("examples", "cxosskychatservice"))); err != nil {
		return err
	}
	for name, source := range skychatServicePackages {
		files, err := filepath.Glob(filepath.Join(skywireCX, source, "*.cx"))
		if err != nil {
			return err
		}
		if len(files) == 0 {
			return fmt.Errorf("%s has no CX files in %s", skywireCX, source)
		}
		target := filepath.Join(folder, "src", name)
		if err := os.MkdirAll(target, 0o755); err != nil {
			return err
		}
		for _, file := range files {
			b, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(target, filepath.Base(file)), b, 0o644); err != nil {
				return err
			}
		}
	}
	return exampleFolderCopy(folder, "cxosskychatservice", out)
}

// exampleFolderCopy copies a folder to examples/name of the site, with an
// index.json of its CX files and an assets.json of the other files, the
// textures and fonts the programs load, which the page copies into bottle's
// filesystem beside the program.
func exampleFolderCopy(folder, name, out string) error {
	target := filepath.Join(out, "examples", name)
	if err := os.CopyFS(target, os.DirFS(folder)); err != nil {
		return err
	}
	names, assets := []string{}, []string{}
	err := filepath.WalkDir(folder, func(p string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(folder, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if strings.HasSuffix(rel, ".cx") {
			names = append(names, rel)
		} else {
			assets = append(assets, rel)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for file, list := range map[string][]string{"index.json": names, "assets.json": assets} {
		sort.Strings(list)
		b, err := json.Marshal(list)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(target, file), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// workstationSeedHome is the home folder of the workstation page.
const workstationSeedHome = "/home/user"

// workstationSeedWrite writes the files the workstation puts in its home
// folder on the first visit, as a JSON object of path and text: the
// examples under examples and web/seed at the top. Folders of
// pictures and fonts, which only the graphics examples use, are left out.
func workstationSeedWrite(out string) error {
	seed := map[string]string{}
	add := func(root, under string) error {
		return filepath.WalkDir(root, func(p string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if entry.Name() == "textures" || entry.Name() == "fonts" {
					return filepath.SkipDir
				}
				return nil
			}
			switch filepath.Ext(p) {
			case ".cx", ".md", ".txt":
			default:
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(root, p)
			if err != nil {
				return err
			}
			seed[path.Join(under, filepath.ToSlash(rel))] = string(b)
			return nil
		})
	}
	if err := add("examples", workstationSeedHome+"/examples"); err != nil {
		return err
	}
	if err := add(filepath.Join("web", "seed"), workstationSeedHome); err != nil {
		return err
	}
	b, err := json.Marshal(seed)
	if err != nil {
		return err
	}
	return os.WriteFile(out, b, 0o644)
}

// gamesCopy copies the examples/games folder, one folder per game. The site
// copies it and writes examples/games/index.json, the names of the games,
// and a files.json in each game: the source files, main.cx first, the
// other files, and whether a source imports sys/gl or sys/glfw. The page
// loads main.cx into the editor and writes the other sources and files
// beside it before a run.
func gamesCopy(out string) error {
	folder := filepath.Join("examples", "games")
	if _, err := os.Stat(folder); err != nil {
		return nil
	}
	target := filepath.Join(out, "examples", "games")
	if err := os.CopyFS(target, os.DirFS(folder)); err != nil {
		return err
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return err
	}
	games := []string{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		games = append(games, entry.Name())
		if err := gameFilesWrite(filepath.Join(folder, entry.Name()), filepath.Join(target, entry.Name())); err != nil {
			return err
		}
	}
	sort.Strings(games)
	b, err := json.Marshal(games)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(target, "index.json"), b, 0o644)
}

var gameGraphicsImport = regexp.MustCompile(`import\s+"sys/(gl|glfw|gltext)"`)

func gameFilesWrite(folder, target string) error {
	type gameFiles struct {
		Sources  []string `json:"sources"`
		Assets   []string `json:"assets"`
		Graphics bool     `json:"graphics"`
	}
	files := gameFiles{Sources: []string{}, Assets: []string{}}
	err := filepath.WalkDir(folder, func(p string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(folder, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		switch {
		case strings.HasSuffix(rel, ".cx"):
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			files.Graphics = files.Graphics || gameGraphicsImport.Match(b)
			files.Sources = append(files.Sources, rel)
		case rel != "README.md":
			files.Assets = append(files.Assets, rel)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if !slices.Contains(files.Sources, "main.cx") {
		return fmt.Errorf("%s has no main.cx", folder)
	}
	sort.Slice(files.Sources, func(i, j int) bool {
		if (files.Sources[i] == "main.cx") != (files.Sources[j] == "main.cx") {
			return files.Sources[i] == "main.cx"
		}
		return files.Sources[i] < files.Sources[j]
	})
	sort.Strings(files.Assets)
	b, err := json.Marshal(files)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(target, "files.json"), b, 0o644)
}
