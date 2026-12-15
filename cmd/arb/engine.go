package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"
	_ "modernc.org/sqlite"
)

type Project struct {
	Primary          struct{ Up, Down, Status []string }
	Bootstrap, Clean []string
	Git              struct {
		Base string
		Max  int `toml:"max_worktrees"`
	}
	Environment struct {
		Default string `toml:"default_profile"`
	}
	Web struct {
		PrimaryURL string `toml:"primary_url"`
	}
	Profiles map[string]Profile
	Archive  struct{ Paths []string }
}
type Profile struct {
	Depends          []string `toml:"depends_on"`
	Up, Down, Status []string
}
type Entry struct {
	Revision, ReviewStatus string
	Actions                []string
	ReviewURL, ReviewTitle string
	Locked                 bool
	Unpublished            int
	Profiles               map[string]string
	Tree
	Primary                                                                 string
	ID                                                                      string
	Created                                                                 int64
	Agent                                                                   string
	Until                                                                   int64
	CreatedByArb, Prepared, Trusted, Recipes, CanStart, CanStop, CanPrepare bool
	LinkedCount, PreparedCount                                              int
	Limits                                                                  Limits
	ProfilesAvailable                                                       []string
	Dirty                                                                   bool
	Activity                                                                int64
	State, URL, Forge, Reason                                               string
	Memory                                                                  int64
}
type Engine struct {
	contextOnly bool
	db          *sql.DB
	dir         string
	cfg         Config
}

func digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func connect() (*Engine, error) {
	c, e := config()
	if e != nil {
		return nil, e
	}
	d := os.Getenv("XDG_DATA_HOME")
	if d == "" {
		d = expand("~/.local/share")
	}
	d = filepath.Join(d, "arboretum")
	if e = os.MkdirAll(d, 0700); e != nil {
		return nil, e
	}
	db, e := sql.Open("sqlite", filepath.Join(d, "arboretum.db")+"?_pragma=busy_timeout(5000)")
	if e != nil {
		return nil, e
	}
	_, e = db.Exec("CREATE TABLE IF NOT EXISTS trees(path TEXT PRIMARY KEY,identity TEXT,created INTEGER,agent TEXT DEFAULT '',until INTEGER DEFAULT 0,trust TEXT DEFAULT '',ready INTEGER DEFAULT 0)")
	if e != nil {
		db.Close()
		return nil, e
	}
	_, e = db.Exec("CREATE TABLE IF NOT EXISTS permissions(root TEXT PRIMARY KEY)")
	return &Engine{db: db, dir: d, cfg: c}, e
}
func (a *Engine) entries() ([]Entry, error) {
	rows, e := inventory(a.cfg)
	if e != nil {
		return nil, e
	}
	result := []Entry{}
	primary := ""
	for _, t := range rows {
		if t.Kind == "Primary" {
			primary = t.Path
		}
		x := Entry{Tree: t, Primary: primary, State: "unknown"}
		dir, err := git(t.Path, "rev-parse", "--absolute-git-dir")
		if err == nil {
			x.ID = digest(primary + "\n" + dir + "\n" + t.Branch)[:16]
			if t.Kind == "Primary" {
				x.ID = digest(primary)[:16]
			}
			_, lockErr := os.Stat(filepath.Join(dir, "locked"))
			x.Locked = lockErr == nil || x.LockReason != ""
			var id string
			if a.db != nil {
				err = a.db.QueryRow("SELECT identity,COALESCE(created,0),agent,until,ready FROM trees WHERE path=?", t.Path).Scan(&id, &x.Created, &x.Agent, &x.Until, &x.Prepared)
			}
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return nil, err
			}
			if t.Kind == "Linked" {
				if id != "" && marker(dir) == id {
					x.ID = id
				} else {
					info, e := os.Stat(dir)
					if e != nil {
						return nil, e
					}
					x.ID = digest(fmt.Sprintf("%s:%s:%d", primary, dir, info.Sys().(*syscall.Stat_t).Ino))[:16]
				}
			}
			if id != x.ID {
				x.Created = 0
				x.Agent = ""
				x.Until = 0
				x.Prepared = false
			}
			x.CreatedByArb = t.Kind == "Linked" && id == x.ID && x.Branch != "(detached)" && marker(dir) == id
			if f, e := os.Stat(filepath.Join(dir, "logs/HEAD")); e == nil {
				x.Activity = f.ModTime().Unix()
			}
		}
		if t.Kind == "Linked" && !a.contextOnly {
			x.Unpublished = -1
			if n, err := git(t.Path, "rev-list", "--count", "HEAD", "--not", "--remotes"); err == nil {
				fmt.Sscan(n, &x.Unpublished)
			}
		}
		if x.Until <= time.Now().Unix() {
			x.Agent = ""
		}
		x.Revision, x.Dirty = worktreeRevision(t.Path)
		result = append(result, x)
	}
	if !a.contextOnly {
		if err := a.describe(result); err != nil {
			return nil, err
		}
	}
	return result, nil
}

// gitSupported requires Git 2.36 for git worktree list -z.
func gitSupported(version string) error {
	var major, minor int
	if _, e := fmt.Sscanf(strings.TrimPrefix(version, "git version "), "%d.%d", &major, &minor); e != nil {
		return fmt.Errorf("unrecognized Git version %q", version)
	}
	if major < 2 || major == 2 && minor < 36 {
		return fmt.Errorf("%s found, Git 2.36 or later required (Ubuntu LTS: add ppa:git-core/ppa)", version)
	}
	return nil
}
func marker(dir string) string {
	b, _ := os.ReadFile(filepath.Join(dir, "arboretum-id"))
	return string(b)
}
func (a *Engine) lock(key string) (func(), error) {
	f, e := os.OpenFile(filepath.Join(a.dir, digest(key)+".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		f.Close()
		return nil, errors.New("operation in progress")
	}
	return func() { f.Close() }, nil
}
func project(p string) (Project, error) {
	var cfg Project
	b, e := os.ReadFile(filepath.Join(p, "arboretum.toml"))
	if os.IsNotExist(e) {
		return cfg, nil
	}
	if e != nil {
		return cfg, e
	}
	e = toml.Unmarshal(b, &cfg)
	return cfg, e
}

type Options struct {
	Repo, From, Profile, Agent, Confirm                                      string
	GitOnly, Prepare, Start, JSON, All, Apply, DeleteBranch, Approve, Revoke bool
	ForceRelease                                                             bool
	Duration                                                                 time.Duration
}

func (a *Engine) selectTree(name string, o Options, create bool) (Entry, error) {
	rows, e := a.entries()
	if e != nil {
		return Entry{}, e
	}
	cur, _ := git(".", "rev-parse", "--show-toplevel")
	local := ""
	for _, x := range rows {
		if x.Path == cur {
			local = x.Primary
		}
	}
	var found []Entry
	for _, x := range rows {
		if o.Repo != "" && o.Repo != x.Project && o.Repo != x.Primary {
			continue
		}
		if create && x.Kind != "Primary" {
			continue
		}
		if !create && name != "" && x.Branch != name && x.Path != name {
			continue
		}
		if name != "(detached)" && (o.Repo == "" || x.Path == cur) && local == x.Primary && (create || name != "" || x.Path == cur) {
			return x, nil
		}
		if name != "" || create || x.Kind == "Primary" {
			found = append(found, x)
		}
	}
	if len(found) != 1 {
		return Entry{}, errors.New("missing or ambiguous checkout, specify --project and branch")
	}
	return found[0], nil
}
func (a *Engine) create(p Entry, name string, o Options) error {
	unlock, e := a.lock("repo:" + p.Primary)
	if e != nil {
		return e
	}
	defer func() {
		if unlock != nil {
			unlock()
		}
	}()
	cfg, e := project(p.Primary)
	if e != nil {
		return e
	}
	if _, e = git(p.Path, "check-ref-format", "--branch", name); e != nil || strings.HasPrefix(name, "-") || strings.HasPrefix(name, "@{") {
		return errors.New("invalid branch")
	}
	rows, e := a.entries()
	if e != nil {
		return e
	}
	found := false
	for _, row := range rows {
		if row.Path == p.Primary && row.Kind == "Primary" && row.ID == p.ID {
			found = true
			if row.LinkedCount >= row.Limits.Worktrees {
				return errors.New("worktree limit reached")
			}
		}
	}
	if !found {
		return errors.New("project changed")
	}
	path, e := filepath.Abs(filepath.Join(expand(a.cfg.Home), filepath.Base(p.Primary), strings.ReplaceAll(name, "/", "-")+"-"+digest(p.Path + name)[:10]))
	if e != nil {
		return e
	}
	if _, e = os.Lstat(path); !os.IsNotExist(e) {
		return errors.New("destination exists")
	}
	args := []string{"worktree", "add"}
	if _, e = git(p.Path, "show-ref", "--verify", "refs/heads/"+name); e == nil {
		args = append(args, path, name)
	} else if _, e = git(p.Path, "show-ref", "--verify", "refs/remotes/origin/"+name); e == nil {
		args = append(args, "--track", "-b", name, path, "origin/"+name)
	} else {
		base := o.From
		if base == "" {
			base = cfg.Git.Base
		}
		if base == "" {
			base = "HEAD"
		}
		sha, err := git(p.Path, "rev-parse", "--verify", "--end-of-options", base+"^{commit}")
		if err != nil {
			return err
		}
		args = append(args, "--no-track", "-b", name, path, sha)
	}
	if _, e = git(p.Path, args...); e != nil {
		return e
	}
	dir, e := git(path, "rev-parse", "--absolute-git-dir")
	if e != nil {
		return e
	}
	id := digest(p.Path + "\n" + dir + "\n" + name)[:16]
	if e = os.WriteFile(filepath.Join(dir, "arboretum-id"), []byte(id), 0600); e != nil {
		return e
	}
	_, e = a.db.Exec("INSERT OR REPLACE INTO trees(path,identity,created) VALUES(?,?,?)", path, id, time.Now().Unix())
	if e != nil {
		return e
	}
	fmt.Println(path)
	unlock()
	unlock = nil
	if !o.Start && !o.Prepare {
		return nil
	}
	x, e := a.selectTree(path, o, false)
	if e != nil {
		return e
	}
	op := "up"
	if o.Prepare {
		op = "bootstrap"
	}
	return a.action(x, op, o)
}
func (a *Engine) action(x Entry, op string, o Options) error {
	if x.ID == "" || x.Prunable != "" {
		return errors.New("missing checkout")
	}
	if x.Kind == "Primary" && (op == "remove" || op == "destroy" || op == "cleanup") {
		return errors.New("cannot remove Primary")
	}
	release, e := a.lock(x.Path)
	if e != nil {
		return e
	}
	defer release()
	fresh, e := a.selectTree(x.Path, Options{}, false)
	if e != nil {
		return e
	}
	if fresh.ID != x.ID || fresh.Branch != x.Branch || fresh.Head != x.Head {
		return errors.New("checkout changed")
	}
	if op == "remove" || op == "destroy" || op == "cleanup" {
		if fresh.Agent != x.Agent || fresh.Until != x.Until || fresh.Revision != x.Revision || fresh.Dirty != x.Dirty || fresh.Prepared != x.Prepared || fresh.Unpublished != x.Unpublished || fresh.Locked != x.Locked {
			return errors.New("checkout or reservation changed, review before removing")
		}
	}
	if op == "trust" {
		return a.authorize(fresh, o)
	}
	if _, e = a.db.Exec("INSERT INTO trees(path,identity,created) VALUES(?,?,0) ON CONFLICT(path) DO UPDATE SET identity=excluded.identity,created=0,agent='',until=0,ready=0 WHERE identity<>excluded.identity", x.Path, x.ID); e != nil {
		return e
	}
	if op == "release" {
		if o.ForceRelease && (fresh.Agent != x.Agent || fresh.Until != x.Until) {
			return errors.New("reservation changed, refresh before overriding")
		}
		if fresh.Agent == "" {
			return nil
		}
		if !o.ForceRelease && o.Agent != fresh.Agent {
			return errors.New("specify the matching --agent or explicitly override with --force")
		}
		result, err := a.db.Exec("UPDATE trees SET agent='',until=0 WHERE path=? AND identity=? AND agent=? AND until=?", x.Path, x.ID, fresh.Agent, fresh.Until)
		if err != nil {
			return err
		}
		count, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if count != 1 {
			return errors.New("reservation changed")
		}
		return nil
	}
	x = fresh
	if x.Agent != "" && x.Agent != o.Agent && op != "destroy" {
		return fmt.Errorf("reserved by %s", x.Agent)
	}
	if op == "reserve" {
		if o.Agent == "" || o.Duration <= 0 {
			return errors.New("provide --agent and a positive duration")
		}
		_, e = a.db.Exec("UPDATE trees SET agent=?,until=? WHERE path=?", o.Agent, time.Now().Add(o.Duration).Unix(), x.Path)
		return e
	}
	return a.recipe(x, op, o)
}
func register(root *cobra.Command) {
	root.AddCommand(&cobra.Command{
		Use: "context", Short: "Summarize local checkout availability without starting services", Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error { return sessionContext() },
	})
	for _, op := range strings.Fields("status check advise doctor create reserve release trust bootstrap up down open remove destroy cleanup prune dashboard") {
		o := Options{}
		cmd := &cobra.Command{Use: op + " [branch]", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
			a, e := connect()
			if e != nil {
				return e
			}
			defer a.db.Close()
			name := ""
			if len(args) > 0 {
				name = args[0]
			}
			if op == "reserve" && !cmd.Flags().Changed("duration") && a.cfg.Reservation.Duration != "" {
				d, err := time.ParseDuration(a.cfg.Reservation.Duration)
				if err != nil {
					return err
				}
				o.Duration = d
			}
			if op == "dashboard" {
				return a.dashboard(name)
			}
			if op == "prune" {
				if name != "" {
					return errors.New("use --project to select the repository")
				}
				p, e := a.selectTree("", o, true)
				if e != nil {
					return e
				}
				args := []string{"worktree", "prune", "--verbose", "--expire=now"}
				if !o.Apply {
					args = append(args, "--dry-run")
				}
				unlock, err := a.lock("repo:" + p.Primary)
				if err != nil {
					return err
				}
				defer unlock()
				command := exec.Command("git", append([]string{"-C", p.Path}, args...)...)
				command.Stdout = os.Stdout
				command.Stderr = os.Stderr
				return command.Run()
			}
			if op == "cleanup" && o.Apply && name != "" {
				target, err := a.selectTree(name, o, false)
				if err != nil {
					return err
				}
				name = target.Path
			}
			if op == "cleanup" && o.Apply && name == "" && !o.All {
				return errors.New("select a branch or confirm --all")
			}
			if op == "doctor" {
				out, e := git(".", "--version")
				if e != nil {
					return e
				}
				if e = gitSupported(out); e != nil {
					return e
				}
				fmt.Println("Git and SQLite ready")
				return nil
			}
			if op == "check" || op == "status" || op == "advise" || op == "cleanup" || op == "down" && o.All {
				rows, e := a.entries()
				if e != nil {
					return e
				}
				var failures []error
				var selected []Entry
				for i := range rows {
					x := &rows[i]
					if o.Repo != "" && x.Project != o.Repo && x.Primary != o.Repo || name != "" && x.Branch != name && x.Path != name {
						continue
					}
					if op == "down" {
						if x.Kind == "Linked" && x.CanStop && x.Prepared {
							failures = append(failures, a.action(*x, op, o))
						}
						continue
					}
					if op == "advise" {
						if x.Kind == "Primary" {
							fmt.Println(x.Project, availability(*x))
						}
						continue
					}
					if op != "check" {
						a.inspect(x)
					}
					selected = append(selected, *x)
					if op == "cleanup" && o.Apply && x.Reason == "eligible" {
						failures = append(failures, a.action(*x, op, o))
					}
					if o.JSON {
						continue
					}
					fmt.Printf("%s %s %s %s %s %s %s\n", x.Project, x.Branch, x.State, x.Agent, x.URL, x.Forge, x.Reason)
				}
				if o.JSON {
					return errors.Join(json.NewEncoder(os.Stdout).Encode(selected), errors.Join(failures...))
				}
				return errors.Join(failures...)
			}
			x, e := a.selectTree(name, o, op == "create")
			if e != nil {
				return e
			}
			if op == "remove" || op == "destroy" {
				a.inspect(&x)
				fmt.Fprintf(os.Stderr, "%s %s dirty=%t unpublished=%d reservation=%s review=%s state=%s profiles=%v cleanup-may-delete-services-and-volumes=%t delete-local-branch=%t\n", x.Path, x.Head, x.Dirty, x.Unpublished, x.Agent, x.ReviewStatus, x.State, x.ProfilesAvailable, x.Prepared, o.DeleteBranch)
			}
			if op == "create" {
				return a.create(x, name, o)
			}
			if op == "open" && x.Kind == "Primary" {
				a.inspect(&x)
				if x.URL == "" {
					return errors.New("no available primary URL")
				}
				return openBrowser(x.URL)
			}
			return a.action(x, op, o)
		}}
		f := cmd.Flags()
		f.StringVar(&o.Repo, "project", "", "Repository name or path")
		f.StringVar(&o.Agent, "agent", "", "Reservation owner")
		switch op {
		case "trust":
			f.BoolVar(&o.Approve, "approve", false, "Allow current and future recipes on all branches, including external contributions")
			f.BoolVar(&o.Revoke, "revoke", false, "Revoke permission")
		case "release":
			f.BoolVar(&o.ForceRelease, "force", false, "Manually override the active reservation")
		case "reserve":
			f.DurationVar(&o.Duration, "duration", 20*time.Minute, "Lease duration")
		case "create":
			f.StringVar(&o.From, "from", "", "Base revision")
			f.BoolVar(&o.Prepare, "prepare", false, "Prepare only")
			f.BoolVar(&o.Start, "up", false, "Prepare and start")
			f.BoolVar(&o.GitOnly, "git-only", false, "Skip recipes")
			cmd.MarkFlagsMutuallyExclusive("prepare", "up", "git-only")
		case "prune":
			f.BoolVar(&o.Apply, "apply", false, "Prune stale Git metadata")
		case "cleanup":
			f.BoolVar(&o.All, "all", false, "Select all eligible checkouts")
			f.BoolVar(&o.Apply, "apply", false, "Remove eligible checkouts")
		case "remove", "destroy":
			if op == "destroy" {
				f.BoolVar(&o.DeleteBranch, "delete-branch", false, "Also delete local branch")
			}
			f.StringVar(&o.Confirm, "confirm", "", "Repeat branch name")
		case "down":
			f.BoolVar(&o.All, "all", false, "All prepared Linked checkouts")
		}
		f.StringVar(&o.Profile, "profile", "", "Environment profile")
		f.BoolVar(&o.JSON, "json", false, "JSON inventory")
		root.AddCommand(cmd)
	}
}
