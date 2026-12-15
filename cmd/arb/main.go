package main

import (
	"bytes"
	"encoding/json"
	"fmt"

	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

type Config struct {
	Depth           int
	Sort            string
	Pinned, Exclude []string
	Reservation     struct{ Duration string }
	Dashboard       struct{ Port int }
	Roots           []string `toml:"roots"`
	Home            string   `toml:"worktree_home"`
}
type Tree struct {
	Pinned               bool
	LockReason, Prunable string
	Project              string `json:"project"`
	Kind                 string `json:"kind"`
	Branch               string `json:"branch"`
	Path                 string `json:"path"`
	Head                 string `json:"head"`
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
		case "locked":
			t.LockReason = v
			if v == "" {
				t.LockReason = "locked"
			}
		case "prunable":
			t.Prunable = v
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

func excluded(c Config, path string) bool {
	for _, v := range c.Exclude {
		if v == filepath.Base(path) || path == canonical(v) || strings.HasPrefix(path, canonical(v)+"/") {
			return true
		}
	}
	return false
}
func inventory(c Config) ([]Tree, error) {
	groups := map[string][]Tree{}
	names := map[string]int{}
	var visit func(string, int) error
	visit = func(dir string, left int) error {
		if excluded(c, dir) {
			return nil
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			raw, e := git(dir, "worktree", "list", "--porcelain", "-z")
			if e != nil {
				return e
			}
			rows := parse(raw)
			if len(rows) == 0 {
				return nil
			}
			root := canonical(rows[0].Path)
			if _, seen := groups[root]; !seen && !excluded(c, root) {
				rows[0].Path = root
				groups[root] = rows
				names[filepath.Base(root)]++
			}
			return nil
		}
		if left <= 0 {
			return nil
		}
		children, e := os.ReadDir(dir)
		if e != nil {
			return e
		}
		for _, d := range children {
			if !d.IsDir() {
				continue
			}
			switch d.Name() {
			case ".git", "node_modules", "vendor", ".venv", ".cache":
				continue
			}
			if e := visit(filepath.Join(dir, d.Name()), left-1); e != nil && !os.IsPermission(e) {
				return e
			}
		}
		return nil
	}
	if c.Depth == 0 {
		c.Depth = 3
	}
	for _, root := range c.Roots {
		if e := visit(canonical(root), c.Depth); e != nil {
			return nil, e
		}
	}
	var keys []string
	rank := func(k string) int {
		for i, p := range c.Pinned {
			if canonical(p) == k || p == filepath.Base(k) && names[p] == 1 {
				return i
			}
		}
		return len(c.Pinned)
	}
	for k, rows := range groups {
		keys = append(keys, k)
		if names[filepath.Base(k)] > 1 {
			for i := range rows {
				rows[i].Project = k
			}
		}
	}
	slices.SortFunc(keys, func(a, b string) int {
		if diff := rank(a) - rank(b); diff != 0 {
			return diff
		}
		if c.Sort == "count" && len(groups[a]) != len(groups[b]) {
			return len(groups[b]) - len(groups[a])
		}
		return strings.Compare(groups[a][0].Project, groups[b][0].Project)
	})
	out := []Tree{}
	for _, k := range keys {
		for i := range groups[k] {
			groups[k][i].Pinned = rank(k) < len(c.Pinned)
		}
		out = append(out, groups[k]...)
	}
	return out, nil
}

var version = "0.3.0"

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
	registerPreferences(root)
	register(root)
	if e := root.Execute(); e != nil {
		os.Exit(1)
	}
}
