package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func fingerprint(x Entry) (string, error) {
	var parts []string
	for _, dir := range []string{x.Primary, x.Path} {
		paths, e := git(dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
		if e != nil {
			return "", e
		}
		local, e := git(dir, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--",
			":(glob)**/.make/**", ":(glob)**/*Makefile*", ":(glob)**/*.mk", ":(glob)**/*.sh", ":(glob)**/Dockerfile*",
			":(glob)**/compose*.yaml", ":(glob)**/compose*.yml", ":(glob)**/docker-compose*.yaml", ":(glob)**/docker-compose*.yml",
			":(exclude,glob)**/vendor/**", ":(exclude,glob)**/node_modules/**")
		if e != nil {
			return "", e
		}
		inputs := strings.Split(paths+"\x00"+local, "\x00")
		sort.Strings(inputs)
		for _, p := range inputs {
			if p == "" {
				continue
			}
			if !recipeFile(p) {
				continue
			}
			if info, e := os.Stat(filepath.Join(dir, p)); e == nil && !info.Mode().IsRegular() {
				continue
			}
			b, e := os.ReadFile(filepath.Join(dir, p))
			if e != nil {
				return "", e
			}
			parts = append(parts, p+"="+digest(string(b)))
		}
		parts = append(parts, "---")
	}
	return digest(strings.Join(parts, "\n")), nil
}

// recipeFile reports whether a path can change what recipes execute, at any depth of the checkout.
func recipeFile(p string) bool {
	dirs := strings.Split(filepath.ToSlash(filepath.Dir(p)), "/")
	for _, d := range dirs {
		if d == "vendor" || d == "node_modules" {
			return false
		}
	}
	for _, d := range dirs {
		if d == ".make" || d == "scripts" || d == "docker" {
			return true
		}
	}
	base := strings.ToLower(filepath.Base(p))
	return strings.Contains(base, "makefile") || strings.HasPrefix(base, "compose") || strings.HasPrefix(base, "docker-compose") || strings.HasPrefix(base, "dockerfile") || strings.HasSuffix(base, ".sh") || strings.HasSuffix(base, ".mk") || p == "arboretum.toml"
}

// previewURL accepts HTTPS on *.localhost, or plain HTTP on a loopback port: OAuth providers only
// accept http://localhost with any port as a redirect URI (RFC 8252, section 7.3).
func previewURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil {
		return false
	}
	switch u.Scheme {
	case "https":
		return strings.HasSuffix(u.Hostname(), ".localhost")
	case "http":
		return (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1") && u.Port() != ""
	}
	return false
}

func (a *Engine) trusted(x Entry) error {
	var approved string
	if e := a.db.QueryRow("SELECT trust FROM trees WHERE path=?", x.Path).Scan(&approved); e != nil {
		return e
	}
	hash, e := fingerprint(x)
	if e != nil {
		return e
	}
	if approved != hash {
		var primary string
		if a.db.QueryRow("SELECT digest FROM approvals WHERE root=?", x.Primary).Scan(&primary) == nil && primary == hash {
			return nil
		}
		return fmt.Errorf("review recipes and run arb trust %s --approve %s", x.Path, hash)
	}
	return nil
}
func (a *Engine) run(x Entry, c Project, op, name string) ([]byte, error) {
	if e := a.trusted(x); e != nil {
		return nil, e
	}
	profile := c.Profiles[name]
	argv := map[string][]string{"up": profile.Up, "down": profile.Down, "status": profile.Status}[op]
	if len(argv) == 0 {
		argv = []string{"make", "--silent", "arb-" + op}
	}
	timeout := 15 * time.Minute
	if op == "status" {
		timeout = 12 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = x.Primary
	cmd.Env = append(os.Environ(), "ARB_PROFILE="+name, "ARB_PROJECT="+x.Project, "ARB_BRANCH="+x.Branch, "ARB_PRIMARY="+x.Primary, "ARB_PATH="+x.Path, "ARB_ID="+x.ID, "ARB_HOST="+x.ID+"."+x.Project+".localhost")
	b, e := cmd.Output()
	if e != nil {
		if f, ok := e.(*exec.ExitError); ok {
			fmt.Fprint(os.Stderr, string(f.Stderr))
		}
		return nil, fmt.Errorf("%s %s: %w", op, name, e)
	}
	return b, nil
}
func order(c Project, name string) ([]string, error) {
	var result []string
	state := map[string]int{}
	var visit func(string) error
	visit = func(n string) error {
		p, ok := c.Profiles[n]
		if !ok || state[n] == 1 {
			return fmt.Errorf("unknown or cyclic profile %q", n)
		}
		if state[n] == 2 {
			return nil
		}
		state[n] = 1
		for _, d := range p.Depends {
			if e := visit(d); e != nil {
				return e
			}
		}
		state[n] = 2
		result = append(result, n)
		return nil
	}
	if name != "" {
		err := visit(name)
		return result, err
	}
	var keys []string
	for n := range c.Profiles {
		keys = append(keys, n)
	}
	sort.Strings(keys)
	for _, n := range keys {
		if e := visit(n); e != nil {
			return nil, e
		}
	}
	return result, nil
}

func (a *Engine) probe(x Entry, c Project, n string) (string, string, int64) {
	var s struct {
		State, URL string
		Memory     int64 `json:"memory_bytes"`
	}
	b, e := a.run(x, c, "status", n)
	if e == nil && json.Unmarshal(b, &s) == nil && s.State != "" {
		if !previewURL(s.URL) || s.State != "running" {
			s.URL = ""
		}
		return s.State, s.URL, s.Memory
	}
	return "unknown", "", 0
}
func (a *Engine) inspect(x *Entry) {
	x.Memory = dockerMemory(x.ID, x.Path)
	x.Reason = "unmanaged"
	if x.Kind == "Primary" {
		c, e := project(x.Primary)
		if e != nil {
			return
		}
		u, e := url.Parse(c.Web.PrimaryURL)
		if e != nil || u.User != nil || u.Scheme != "https" || !(strings.HasSuffix(u.Hostname(), ".local") || strings.HasSuffix(u.Hostname(), ".localhost")) {
			return
		}
		client := http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		res, e := client.Head(u.String())
		if e == nil {
			res.Body.Close()
			if res.StatusCode < 500 {
				x.URL = u.String()
				x.State = "running"
			}
		}
		return
	}
	if !x.Managed {
		return
	}
	x.Reason = "unverified"

	if x.Locked {
		x.Reason = "locked"
	} else if x.Dirty {
		x.Reason = "dirty"
	} else if x.Agent != "" {
		x.Reason = "reserved"
	} else {
		forge(x)
	}
	c, e := project(x.Primary)
	if e != nil {
		return
	}
	names, e := order(c, "")
	if e != nil {
		return
	}
	for _, n := range names {
		state, address, mem := a.probe(*x, c, n)
		if x.Profiles == nil {
			x.Profiles = map[string]string{}
		}
		x.Profiles[n] = state
		if x.State != "running" || state == "running" {
			x.State = state
		}
		if address != "" {
			x.URL = address
		}
		if mem > 0 {
			x.Memory = mem
		}
	}
}
func (a *Engine) recipe(x Entry, op string, o Options) error {
	c, e := project(x.Primary)
	if e != nil {
		return e
	}
	switch op {
	case "trust":
		h, e := fingerprint(x)
		if e != nil {
			return e
		}
		if o.Confirm != h {
			return fmt.Errorf("review %s and %s then repeat with --approve %s", x.Primary, x.Path, h)
		}
		if x.Kind == "Primary" {
			_, e = a.db.Exec("INSERT OR REPLACE INTO approvals(root,digest) VALUES(?,?)", x.Primary, h)
			return e
		}
		_, e = a.db.Exec("UPDATE trees SET trust=? WHERE path=?", h, x.Path)
		return e
	case "remove", "prune", "destroy":
		return a.remove(x, c, op, o)
	case "open":
		a.inspect(&x)
		if x.URL == "" {
			return errors.New("no available preview")
		}
		return openBrowser(x.URL)
	}
	if len(c.Profiles) == 0 {
		return errors.New("no profiles configured")
	}
	var ready int
	if e = a.db.QueryRow("SELECT ready FROM trees WHERE path=?", x.Path).Scan(&ready); e != nil {
		return e
	}
	if op == "up" {
		requested := o.Profile
		if requested == "" {
			requested = c.Environment.Default
		}
		if requested == "" {
			requested = "qa"
		}
		if _, err := order(c, requested); err != nil {
			return err
		}
	}
	if op == "bootstrap" || op == "up" && ready == 0 {
		if _, e = a.run(x, c, "bootstrap", ""); e != nil {
			return e
		}
		if _, e = a.db.Exec("UPDATE trees SET ready=1 WHERE path=?", x.Path); e != nil {
			return e
		}
		if op == "bootstrap" {
			return nil
		}
	}
	name := o.Profile
	if op == "up" && name == "" {
		name = c.Environment.Default
		if name == "" {
			name = "qa"
		}
	}
	names, e := order(c, name)
	if e != nil {
		return e
	}
	if op == "down" {
		if name != "" {
			for k := range c.Profiles {
				if k == name {
					continue
				}
				deps, e := order(c, k)
				if e != nil {
					return e
				}
				for _, d := range deps {
					if d == name {
						s, _, _ := a.probe(x, c, k)
						if s != "stopped" {
							return fmt.Errorf("stop %s first", k)
						}
					}
				}
			}
			names = []string{name}
		}
		for i, j := 0, len(names)-1; i < j; i, j = i+1, j-1 {
			names[i], names[j] = names[j], names[i]
		}
	}
	for _, n := range names {
		if op == "up" {
			state, _, _ := a.probe(x, c, n)
			if state == "running" {
				continue
			}
		}
		if _, e = a.run(x, c, op, n); e != nil {
			return e
		}
	}
	return nil
}
