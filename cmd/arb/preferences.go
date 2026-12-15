package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
)

type Limits struct{ Worktrees, Prepared int }
type Preference struct{ Value, Source string }

var defaults = map[string]string{
	"roots": "", "worktree_home": "~/worktrees", "discovery.depth": "3", "discovery.exclude": "",
	"display.pinned": "", "display.sort": "name", "limits.worktrees": "3", "limits.prepared": "3",
	"reservation.duration": "20m", "dashboard.port": "8443",
}

func configPath() string {
	dir, _ := os.UserConfigDir()
	return filepath.Join(dir, "arboretum", "config.toml")
}
func canonical(path string) string {
	p, _ := filepath.Abs(expand(path))
	if v, e := filepath.EvalSymlinks(p); e == nil {
		return v
	}
	return p
}
func paths(s string) []string {
	var result []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			result = append(result, p)
		}
	}
	return result
}
func rawConfig() (map[string]any, error) {
	data := map[string]any{}
	b, e := os.ReadFile(configPath())
	if os.IsNotExist(e) {
		return data, nil
	}
	if e != nil {
		return nil, e
	}
	return data, toml.Unmarshal(b, &data)
}
func section(data map[string]any, key string) map[string]any {
	v, _ := data[key].(map[string]any)
	if v == nil {
		v = map[string]any{}
		data[key] = v
	}
	return v
}
func setting(data map[string]any, key, root string) (map[string]any, string) {
	if root != "" && strings.HasPrefix(key, "limits.") {
		data = section(section(data, "projects"), root)
	}
	if s, k, ok := strings.Cut(key, "."); ok {
		return section(data, s), k
	}
	return data, key
}
func typed(key, value string) (any, error) {
	if _, ok := defaults[key]; !ok {
		return nil, fmt.Errorf("unknown preference %q", key)
	}
	switch key {
	case "roots", "discovery.exclude", "display.pinned":
		return paths(value), nil
	case "display.sort":
		if value == "name" || value == "count" {
			return value, nil
		}
	case "worktree_home":
		if filepath.IsAbs(expand(value)) {
			return value, nil
		}
	case "reservation.duration":
		if d, e := time.ParseDuration(value); e == nil && d > 0 {
			return value, nil
		}
	default:
		if n, e := strconv.Atoi(value); e == nil && n > 0 && n <= 65535 {
			return n, nil
		}
	}
	return nil, fmt.Errorf("invalid %s: %q", key, value)
}
func preferences(data map[string]any, root string) (map[string]Preference, error) {
	result := map[string]Preference{}
	for key, v := range defaults {
		source := "default"
		for _, scope := range []string{"", root} {
			m, k := setting(data, key, scope)
			if val, ok := m[k]; ok {
				source = "personal"
				if scope != "" && strings.HasPrefix(key, "limits.") {
					source = "project preference"
				}
				if list, ok := val.([]any); ok {
					var ps []string
					for _, p := range list {
						ps = append(ps, fmt.Sprint(p))
					}
					v = strings.Join(ps, ", ")
				} else {
					v = fmt.Sprint(val)
				}
			}
		}
		if key == "roots" && os.Getenv("WT_ROOTS") != "" {
			v = strings.Join(filepath.SplitList(os.Getenv("WT_ROOTS")), ", ")
			source = "WT_ROOTS"
		}
		if key == "worktree_home" && os.Getenv("WT_HOME") != "" {
			v = os.Getenv("WT_HOME")
			source = "WT_HOME"
		}
		if _, e := typed(key, v); e != nil {
			return nil, e
		}
		result[key] = Preference{v, source}
	}
	return result, nil
}
func config() (Config, error) {
	var c Config
	data, e := rawConfig()
	if e != nil {
		return c, e
	}
	p, e := preferences(data, "")
	if e != nil {
		return c, e
	}
	c.Home = p["worktree_home"].Value
	c.Roots = paths(p["roots"].Value)
	if len(c.Roots) == 0 {
		root, e := git(".", "rev-parse", "--show-toplevel")
		if e != nil {
			root = "."
		}
		c.Roots = []string{root}
	}
	c.Depth, _ = strconv.Atoi(p["discovery.depth"].Value)
	c.Exclude = paths(p["discovery.exclude"].Value)
	c.Pinned = paths(p["display.pinned"].Value)
	c.Sort = p["display.sort"].Value
	c.Reservation.Duration = p["reservation.duration"].Value
	c.Dashboard.Port, _ = strconv.Atoi(p["dashboard.port"].Value)
	return c, nil
}
func limits(root string) (Limits, error) {
	data, e := rawConfig()
	if e != nil {
		return Limits{}, e
	}
	p, e := preferences(data, root)
	if e != nil {
		return Limits{}, e
	}
	w, _ := strconv.Atoi(p["limits.worktrees"].Value)
	n, _ := strconv.Atoi(p["limits.prepared"].Value)
	return Limits{w, n}, nil
}
func (a *Engine) change(root string, changes map[string]*string) error {
	unlock, e := a.lock("preferences")
	if e != nil {
		return e
	}
	defer unlock()
	data, e := rawConfig()
	if e != nil {
		return e
	}
	for key, value := range changes {
		if root != "" && !strings.HasPrefix(key, "limits.") {
			return errors.New("only limits can be changed per project")
		}
		if _, ok := defaults[key]; !ok {
			return fmt.Errorf("unknown preference %s", key)
		}
		m, k := setting(data, key, root)
		if value == nil {
			delete(m, k)
			continue
		}
		v, e := typed(key, *value)
		if e != nil {
			return e
		}
		m[k] = v
	}
	b, e := toml.Marshal(data)
	if e != nil {
		return e
	}
	path := configPath()
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".arb-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e = errors.Join(e, f.Close()); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func (a *Engine) settings(root string, only bool) (map[string]Preference, error) {
	data, e := rawConfig()
	if e != nil {
		return nil, e
	}
	p, e := preferences(data, root)
	if e != nil {
		return nil, e
	}
	if only {
		for k, v := range p {
			if v.Source == "default" {
				delete(p, k)
			}
		}
	}
	return p, nil
}
func (a *Engine) toggle(op, path string) error {
	key := "display.pinned"
	if op == "exclude" || op == "include" {
		key = "discovery.exclude"
	}
	p, e := a.settings("", false)
	if e != nil {
		return e
	}
	values := slices.DeleteFunc(paths(p[key].Value), func(v string) bool { return v == path })
	if op == "pin" || op == "exclude" {
		values = append(values, path)
	}
	v := strings.Join(values, ", ")
	return a.change("", map[string]*string{key: &v})
}
func registerPreferences(root *cobra.Command) {
	cfg := &cobra.Command{Use: "config"}
	root.AddCommand(cfg)
	for _, op := range []string{"show", "set", "unset", "migrate", "pin", "unpin", "exclude", "include"} {
		var repo string
		var only bool
		argc := 1
		if op == "show" || op == "migrate" {
			argc = 0
		}
		if op == "set" {
			argc = 2
		}
		cmd := &cobra.Command{Use: op, Args: cobra.ExactArgs(argc), RunE: func(cmd *cobra.Command, args []string) error {
			a, e := connect()
			if e != nil {
				return e
			}
			defer a.db.Close()
			if repo != "" {
				x, e := a.selectTree("", Options{Repo: repo}, true)
				if e != nil {
					return e
				}
				repo = x.Primary
			}
			switch op {
			case "show":
				p, e := a.settings(repo, only)
				if e != nil {
					return e
				}
				out := json.NewEncoder(os.Stdout)
				out.SetIndent("", "  ")
				return out.Encode(p)
			case "set":
				return a.change(repo, map[string]*string{args[0]: &args[1]})
			case "unset":
				return a.change(repo, map[string]*string{args[0]: nil})
			case "migrate":
				return a.migrateLimits()
			default:
				path := args[0]
				if strings.Contains(path, "/") {
					path = canonical(path)
				} else if op == "pin" || op == "exclude" {
					x, e := a.selectTree("", Options{Repo: path}, true)
					if e != nil {
						return e
					}
					path = x.Primary
				} else {
					p, e := a.settings("", false)
					if e != nil {
						return e
					}
					key := "display.pinned"
					if op == "include" {
						key = "discovery.exclude"
					}
					var matches []string
					for _, v := range paths(p[key].Value) {
						if filepath.Base(v) == path {
							matches = append(matches, v)
						}
					}
					if len(matches) != 1 {
						return errors.New("specify an unambiguous path")
					}
					path = matches[0]
				}
				return a.toggle(op, path)
			}
		}}
		if op == "show" {
			cmd.Flags().BoolVar(&only, "overrides", false, "Only custom values")
		}
		if op == "show" || op == "set" || op == "unset" || op == "migrate" {
			cfg.AddCommand(cmd)
			if op != "migrate" {
				cmd.Flags().StringVar(&repo, "project", "", "Project for personal limits")
			}
		} else {
			root.AddCommand(cmd)
		}
	}
}
func (a *Engine) migrateLimits() error {
	rows, e := inventory(a.cfg)
	if e != nil {
		return e
	}
	for _, x := range rows {
		if x.Kind != "Primary" {
			continue
		}
		c, e := project(x.Path)
		if e != nil {
			return e
		}
		if c.Git.Max <= 0 {
			continue
		}
		p, e := a.settings(x.Path, false)
		if e != nil {
			return e
		}
		if p["limits.worktrees"].Source != "default" {
			continue
		}
		v := strconv.Itoa(c.Git.Max)
		if e = a.change(x.Path, map[string]*string{"limits.worktrees": &v}); e != nil {
			return e
		}
		fmt.Println(x.Path, v)
	}
	return nil
}
