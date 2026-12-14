package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"
)

type Config struct {
	Reservation struct{ Duration string }
	Dashboard   struct{ Port int }
	Roots       []string `toml:"roots"`
	Home        string   `toml:"worktree_home"`
}
type Tree struct {
	Project string `json:"project"`
	Kind    string `json:"kind"`
	Branch  string `json:"branch"`
	Path    string `json:"path"`
	Head    string `json:"head"`
}

func git(dir string, args ...string) (string, error) {
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr bytes.Buffer
	c.Stderr = &stderr
	b, e := c.Output()
	if e != nil {
		return "", fmt.Errorf("%s: %w %s", dir, e, stderr.String())
	}
	return strings.TrimSuffix(string(b), "\n"), nil
}
func parse(raw string) []Tree {
	var rows []Tree
	for _, field := range strings.Split(raw, "\x00") {
		k, v, _ := strings.Cut(field, " ")
		if k == "worktree" {
			kind := "Linked"
			if len(rows) == 0 {
				kind = "Primary"
			}
			rows = append(rows, Tree{Path: v, Kind: kind, Branch: "(detached)"})
		}
		if len(rows) == 0 {
			continue
		}
		t := &rows[len(rows)-1]
		t.Project = filepath.Base(rows[0].Path)
		switch k {
		case "HEAD":
			t.Head = v
		case "branch":
			t.Branch = strings.TrimPrefix(v, "refs/heads/")
		case "bare":
			return nil
		}
	}
	return rows
}
func expand(p string) string {
	if strings.HasPrefix(p, "~/") {
		return filepath.Join(os.Getenv("HOME"), p[2:])
	}
	return p
}
func config() (Config, error) {
	c := Config{Home: "~/worktrees"}
	dir, e := os.UserConfigDir()
	if e != nil {
		return c, e
	}
	b, e := os.ReadFile(filepath.Join(dir, "arboretum/config.toml"))
	if e == nil {
		if e = toml.Unmarshal(b, &c); e != nil {
			return c, e
		}
	} else if !os.IsNotExist(e) {
		return c, e
	}
	if roots := os.Getenv("WT_ROOTS"); roots != "" {
		c.Roots = filepath.SplitList(roots)
	}
	if h := os.Getenv("WT_HOME"); h != "" {
		c.Home = h
	}
	if len(c.Roots) == 0 {
		p, e := git(".", "rev-parse", "--show-toplevel")
		if e != nil {
			p = "."
		}
		c.Roots = []string{p}
	}
	return c, nil
}
func inventory(c Config) ([]Tree, error) {
	out := []Tree{}
	seen := map[string]bool{}
	for _, root := range c.Roots {
		root = expand(root)
		dirs := []string{root}
		if _, e := os.Stat(filepath.Join(root, ".git")); os.IsNotExist(e) {
			entries, e := os.ReadDir(root)
			if e != nil {
				return nil, e
			}
			dirs = nil
			for _, d := range entries {
				if d.IsDir() {
					dirs = append(dirs, filepath.Join(root, d.Name()))
				}
			}
		}
		for _, dir := range dirs {
			if _, e := os.Stat(filepath.Join(dir, ".git")); e != nil {
				continue
			}
			raw, e := git(dir, "worktree", "list", "--porcelain", "-z")
			if e != nil {
				return nil, e
			}
			rows := parse(raw)
			if len(rows) == 0 || seen[rows[0].Path] {
				continue
			}
			seen[rows[0].Path] = true
			out = append(out, rows...)
		}
	}
	orderProjects(out)
	return out, nil
}

func orderProjects(rows []Tree) {
	counts := make(map[string]int)
	for _, row := range rows {
		counts[row.Project]++
	}
	// Keep each primary before its linked worktrees for Engine.entries.
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i].Project, rows[j].Project
		if counts[a] == counts[b] {
			return a < b
		}
		return counts[a] > counts[b]
	})
}

var version = "0.1.0-dev"

func main() {
	root := &cobra.Command{Use: "arb", Short: "Manage local Git worktrees", Version: version, SilenceUsage: true}
	var asJSON bool
	list := &cobra.Command{Use: "list", Short: "List primary and linked checkouts", Args: cobra.NoArgs, RunE: func(_ *cobra.Command, _ []string) error {
		c, e := config()
		if e != nil {
			return e
		}
		rows, e := inventory(c)
		if e != nil {
			return e
		}
		if asJSON {
			return json.NewEncoder(os.Stdout).Encode(rows)
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 4, 3, ' ', 0)
		fmt.Fprintln(w, "PROJECT\tTYPE\tBRANCH\tPATH")
		for _, t := range rows {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", t.Project, t.Kind, t.Branch, t.Path)
		}
		return w.Flush()
	}}
	list.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	root.AddCommand(list)
	register(root)
	if e := root.Execute(); e != nil {
		os.Exit(1)
	}
}
