package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func forge(x *Entry) {
	x.Reason = "no remote"
	remote, e := git(x.Primary, "remote", "get-url", "origin")
	if e != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	var state, sha string
	x.Reason = "forge unavailable"
	switch {
	case strings.HasPrefix(remote, "https://github.com/") || strings.HasPrefix(remote, "git@github.com:"):
		cmd = exec.CommandContext(ctx, "gh", "pr", "list", "--state", "all", "--head", x.Branch, "--limit", "1", "--json", "state,headRefOid,isCrossRepository,title,url")
		cmd.Dir = x.Primary
		b, e := cmd.Output()
		var r []struct {
			State, HeadRefOid, Title, URL string
			IsCrossRepository             bool
		}
		if e != nil || json.Unmarshal(b, &r) != nil {
			return
		}
		if len(r) != 1 {
			x.Reason = "no review"
			return
		}
		if r[0].IsCrossRepository {
			x.Reason = "fork review"
			return
		}
		state = strings.ToLower(r[0].State)
		sha = r[0].HeadRefOid
		x.ReviewTitle = r[0].Title
		if strings.HasPrefix(r[0].URL, "https://github.com/") {
			x.ReviewURL = r[0].URL
		}
	case strings.HasPrefix(remote, "https://gitlab.com/") || strings.HasPrefix(remote, "git@gitlab.com:"):
		cmd = exec.CommandContext(ctx, "glab", "api", "projects/:id/merge_requests?source_branch="+url.QueryEscape(x.Branch)+"&order_by=updated_at&per_page=1")
		cmd.Dir = x.Primary
		b, e := cmd.Output()
		var r []struct {
			State, Sha, Title string
			URL               string `json:"web_url"`
			Source            int    `json:"source_project_id"`
			Target            int    `json:"target_project_id"`
		}
		if e != nil || json.Unmarshal(b, &r) != nil {
			return
		}
		if len(r) != 1 {
			x.Reason = "no review"
			return
		}
		if r[0].Source != r[0].Target {
			x.Reason = "fork review"
			return
		}
		state = r[0].State
		sha = r[0].Sha
		x.ReviewTitle = r[0].Title
		if strings.HasPrefix(r[0].URL, "https://gitlab.com/") {
			x.ReviewURL = r[0].URL
		}
	default:
		x.Reason = "unsupported remote"
		return
	}
	x.Forge = state
	x.Reason = "review open"
	if state == "merged" || state == "closed" {
		x.Reason = "different HEAD"
	}
	if (state == "merged" || state == "closed") && sha == x.Head {
		x.Reason = "eligible"
	}
}
func (a *Engine) archive(x Entry, c Project) error {
	paths := c.Archive.Paths
	if len(paths) == 0 {
		paths = []string{".verify/evidence"}
	}
	dst := filepath.Join(a.dir, "archives", x.Project, x.ID, time.Now().UTC().Format("20060102T150405.000000000Z"))
	for i, p := range paths {
		if !filepath.IsLocal(p) || filepath.Clean(p) == "." {
			return errors.New("invalid archive path")
		}
		source := filepath.Join(x.Path, p)
		if _, e := os.Lstat(source); os.IsNotExist(e) {
			continue
		}
		resolved, e := filepath.EvalSymlinks(source)
		if e != nil || resolved != source {
			return errors.New("invalid evidence location")
		}
		if e = os.MkdirAll(dst, 0700); e != nil {
			return e
		}
		if e = os.CopyFS(filepath.Join(dst, fmt.Sprint(i)), os.DirFS(source)); e != nil {
			return e
		}
		meta, _ := json.Marshal(x)
		if e = os.WriteFile(filepath.Join(dst, "metadata.json"), meta, 0600); e != nil {
			return e
		}
	}
	return nil
}
func (a *Engine) remove(x Entry, c Project, op string, o Options) error {
	release, e := a.lock("repo:" + x.Primary)
	if e != nil {
		return e
	}
	defer release()
	if op == "prune" {
		a.inspect(&x)
		if x.Reason != "eligible" {
			return errors.New("no longer eligible")
		}
	} else if o.Confirm != x.Branch {
		return errors.New("repeat branch with --confirm")
	}
	if op != "destroy" && x.Dirty {
		return errors.New("uncommitted changes")
	}
	dir, e := git(x.Path, "rev-parse", "--absolute-git-dir")
	if e != nil {
		return e
	}
	if _, e = os.Stat(filepath.Join(dir, "locked")); !os.IsNotExist(e) {
		return errors.New("locked checkout")
	}
	if branch, err := git(x.Path, "symbolic-ref", "--short", "HEAD"); err != nil || branch != x.Branch || marker(dir) != x.ID {
		return errors.New("checkout identity changed")
	}
	if e = a.archive(x, c); e != nil && !(op == "destroy" && o.Apply) {
		return fmt.Errorf("archive failed: %w", e)
	}
	var ready int
	if e = a.db.QueryRow("SELECT ready FROM trees WHERE path=?", x.Path).Scan(&ready); e != nil {
		return e
	}
	if ready != 0 {
		if len(c.Profiles) == 0 {
			return errors.New("missing cleanup configuration")
		}
		if _, e = a.run(x, c, "clean", ""); e != nil {
			return e
		}
	}
	head, e := git(x.Path, "rev-parse", "HEAD")
	if e != nil || head != x.Head {
		return errors.New("HEAD changed")
	}
	args := []string{"worktree", "remove"}
	if op == "destroy" {
		args = append(args, "--force")
	}
	if _, e = git(x.Primary, append(args, x.Path)...); e != nil {
		return e
	}
	if op != "remove" {
		if _, e = git(x.Primary, "update-ref", "-d", "refs/heads/"+x.Branch, x.Head); e != nil {
			return e
		}
	}
	_, e = a.db.Exec("DELETE FROM trees WHERE path=?", x.Path)
	return e
}
