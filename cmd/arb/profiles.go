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
	var ok bool
	if err := a.db.QueryRow("SELECT EXISTS(SELECT 1 FROM permissions WHERE root=?)", x.Primary).Scan(&ok); err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("recipes disabled: review %s and use arb trust --approve to allow current and future recipes on all branches", x.Primary)
	}
	return nil
}
func (a *Engine) authorize(x Entry, o Options) error {
	if o.Approve == o.Revoke {
		return errors.New("choose --approve for current and future recipes on all branches, including external contributions, or --revoke")
	}
	if o.Revoke {
		_, e := a.db.Exec("DELETE FROM permissions WHERE root=?", x.Primary)
		return e
	}
	if !x.Recipes {
		return errors.New("no project recipes")
	}
	_, e := a.db.Exec("INSERT OR IGNORE INTO permissions(root) VALUES(?)", x.Primary)
	return e
}
func (a *Engine) describe(rows []Entry) error {
	type summary struct {
		c             Project
		linked, ready int
		trusted       bool
		l             Limits
	}
	projects := map[string]*summary{}
	for _, x := range rows {
		if x.Kind == "Primary" {
			c, e := project(x.Primary)
			if e != nil {
				return e
			}
			l, e := limits(x.Primary)
			if e != nil {
				return e
			}
			projects[x.Primary] = &summary{c: c, trusted: a.trusted(x) == nil, l: l}
		} else if x.Prunable == "" {
			g := projects[x.Primary]
			g.linked++
			if x.Prepared {
				g.ready++
			}
		}
	}
	for i := range rows {
		x := &rows[i]
		g := projects[x.Primary]
		c := g.c
		x.Limits = g.l
		x.LinkedCount = g.linked
		x.PreparedCount = g.ready
		x.Trusted = g.trusted
		x.Recipes = len(c.Profiles)+len(c.Bootstrap)+len(c.Clean)+len(c.Primary.Up)+len(c.Primary.Down)+len(c.Primary.Status) > 0
		if x.Kind == "Primary" {
			x.CanStart = len(c.Primary.Up) > 0
			x.CanStop = len(c.Primary.Down) > 0
			continue
		}
		if x.ID == "" || x.Prunable != "" {
			continue
		}
		x.CanStart = len(c.Profiles) > 0
		x.CanStop = x.CanStart
		x.CanPrepare = x.CanStart || len(c.Bootstrap) > 0
		for n := range c.Profiles {
			x.ProfilesAvailable = append(x.ProfilesAvailable, n)
		}
		sort.Strings(x.ProfilesAvailable)
	}
	return nil
}
func (a *Engine) run(x Entry, c Project, op, name string) ([]byte, error) {
	profile := c.Profiles[name]
	argv := map[string][]string{"up": profile.Up, "down": profile.Down, "status": profile.Status}[op]
	if x.Kind == "Primary" {
		argv = map[string][]string{"up": c.Primary.Up, "down": c.Primary.Down, "status": c.Primary.Status}[op]
		if len(argv) == 0 {
			return nil, errors.New("operation not configured on Primary")
		}
	} else if op == "bootstrap" {
		argv = c.Bootstrap
	} else if op == "clean" {
		argv = c.Clean
	}
	if len(argv) == 0 {
		argv = []string{"make", "--silent", "arb-" + op}
	}
	if e := a.trusted(x); e != nil {
		return nil, e
	}
	timeout := 15 * time.Minute
	if op == "status" {
		timeout = 12 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = x.Primary
	cmd.Env = append(os.Environ(), "ARB_PROFILE="+name, "ARB_PROJECT="+filepath.Base(x.Primary), "ARB_BRANCH="+x.Branch, "ARB_PRIMARY="+x.Primary, "ARB_PATH="+x.Path, "ARB_ID="+x.ID, "ARB_HOST="+x.ID+"."+filepath.Base(x.Primary)+".localhost")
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
	x.Reason = "primary"
	if x.Kind == "Primary" {
		c, e := project(x.Primary)
		if e != nil {
			return
		}
		if len(c.Primary.Status) > 0 {
			x.State, x.URL, x.Memory = a.probe(*x, c, "")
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
			if res.StatusCode < 400 {
				x.URL = u.String()
				x.State = "running"
			}
		}
		return
	}
	if x.ID == "" || x.Prunable != "" {
		x.Reason = "missing"
		return
	}
	x.Reason = "unverified"

	if x.Branch != "(detached)" {
		forge(x)
		x.ReviewStatus = x.Forge
		if x.ReviewStatus == "" {
			x.ReviewStatus = x.Reason
		}
	}
	if x.Branch == "(detached)" {
		x.Reason = "detached"
	} else if x.Locked {
		x.Reason = "locked"
	} else if x.Dirty {
		x.Reason = "dirty"
	} else if x.Agent != "" {
		x.Reason = "reserved"
	} else {
		if x.Unpublished != 0 && x.Reason == "eligible" {
			x.Reason = "unpublished"
		}
	}
	c, e := project(x.Primary)
	if e != nil {
		return
	}
	if !x.Prepared {
		x.State = "absent"
		return
	}
	if len(c.Profiles) == 0 {
		x.State = "stopped"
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
	case "remove", "cleanup", "destroy":
		return a.remove(x, c, op, o)
	case "open":
		a.inspect(&x)
		if x.URL == "" {
			return errors.New("no available preview")
		}
		return openBrowser(x.URL)
	}
	if x.Kind == "Primary" {
		_, e = a.run(x, c, op, "")
		return e
	}
	if len(c.Profiles) == 0 && !(op == "bootstrap" && len(c.Bootstrap) > 0) {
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
		unlock, err := a.lock("repo:" + x.Primary)
		if err != nil {
			return err
		}
		defer unlock()
		current, err := a.selectTree(x.Path, Options{}, false)
		if err != nil {
			return err
		}
		if current.ID != x.ID {
			return errors.New("checkout changed")
		}
		if !current.Prepared && current.PreparedCount >= current.Limits.Prepared {
			return errors.New("prepared environment limit reached")
		}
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
