package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func sandbox(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for k, v := range map[string]string{"HOME": dir, "WT_ROOTS": dir + "/repos", "WT_HOME": dir + "/linked", "XDG_CONFIG_HOME": dir + "/config", "XDG_DATA_HOME": dir + "/data"} {
		t.Setenv(k, v)
	}
	return dir
}
func fixture(t *testing.T, path string) {
	t.Helper()
	if e := os.MkdirAll(path, 0700); e != nil {
		t.Fatal(e)
	}
	for _, args := range [][]string{{"init", "-b", "main"}, {"-c", "user.name=Test", "-c", "user.email=t@example.org", "commit", "--allow-empty", "-m", "fixture"}} {
		if _, e := git(path, args...); e != nil {
			t.Fatal(e)
		}
	}
}
func testEngine(t *testing.T) *Engine {
	t.Helper()
	a, e := connect()
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { a.db.Close() })
	return a
}
func checkout(t *testing.T, a *Engine, name string) Entry {
	t.Helper()
	x, e := a.selectTree(name, Options{}, false)
	if e != nil {
		t.Fatal(e)
	}
	return x
}
func TestDiscoveryAndPersonalSettings(t *testing.T) {
	dir := sandbox(t)
	root := dir + "/repos"
	for _, s := range []string{"a/api", "b/api", "a/api/sub", "vendor/skip", "packages/tool", "z"} {
		fixture(t, root+"/"+s)
	}
	a := testEngine(t)
	rows, e := inventory(a.cfg)
	if e != nil || len(rows) != 4 || rows[0].Project == rows[1].Project {
		t.Fatal(rows, e)
	}
	if e = a.toggle("pin", root+"/z"); e != nil {
		t.Fatal(e)
	}
	if e = a.toggle("exclude", root+"/a"); e != nil {
		t.Fatal(e)
	}
	b := testEngine(t)
	rows, e = inventory(b.cfg)
	if e != nil || len(rows) != 3 || rows[0].Project != "z" || !rows[0].Pinned || rows[1].Project != "api" {
		t.Fatal(rows, e)
	}
}
func TestExternalDetachedAndReservationRace(t *testing.T) {
	dir := sandbox(t)
	root := dir + "/repos/project"
	fixture(t, root)
	if _, e := git(root, "worktree", "add", "--detach", dir+"/other"); e != nil {
		t.Fatal(e)
	}
	a := testEngine(t)
	for _, path := range []string{root, dir + "/other"} {
		x := checkout(t, a, path)
		var wg sync.WaitGroup
		results := make(chan error, 2)
		for _, owner := range []string{"first", "second"} {
			wg.Go(func() { results <- a.action(x, "reserve", Options{Agent: owner, Duration: time.Minute}) })
		}
		wg.Wait()
		if (<-results == nil) == (<-results == nil) {
			t.Fatal("expected exactly one reservation")
		}
		current := checkout(t, a, path)
		if e := a.action(current, "release", Options{Agent: current.Agent}); e != nil {
			t.Fatal(e)
		}
	}
	x := checkout(t, a, dir+"/other")
	if _, e := git(root, "worktree", "lock", "--reason", "offline", x.Path); e != nil {
		t.Fatal(e)
	}
	if checkout(t, a, x.Path).LockReason != "offline" || a.action(x, "destroy", Options{Confirm: x.Path}) == nil {
		t.Fatal("lock ignored")
	}
	if _, e := git(root, "worktree", "unlock", x.Path); e != nil {
		t.Fatal(e)
	}
	if e := a.action(x, "remove", Options{Confirm: x.Path}); e != nil {
		t.Fatal(e)
	}
}
func TestPreparedAndLinkedLimits(t *testing.T) {
	dir := sandbox(t)
	root := dir + "/repos/project"
	fixture(t, root)
	if e := os.WriteFile(root+"/arboretum.toml", []byte("bootstrap=['true']\n[primary]\nup=['true']\ndown=['true']\n"), 0600); e != nil {
		t.Fatal(e)
	}
	a := testEngine(t)
	one, two := "1", "2"
	if e := a.change(root, map[string]*string{"limits.worktrees": &two, "limits.prepared": &one}); e != nil {
		t.Fatal(e)
	}
	primary := checkout(t, a, root)
	if e := a.action(primary, "trust", Options{Approve: true}); e != nil {
		t.Fatal(e)
	}
	if e := a.action(primary, "up", Options{}); e != nil {
		t.Fatal(e)
	}
	if _, e := git(root, "worktree", "add", "-b", "other", dir+"/external"); e != nil {
		t.Fatal(e)
	}
	if e := a.create(primary, "topic", Options{Prepare: true}); e != nil {
		t.Fatal(e)
	}
	if e := a.create(primary, "third", Options{}); e == nil || !strings.Contains(e.Error(), "limit") {
		t.Fatal(e)
	}
	other := checkout(t, a, dir+"/external")
	if other.PreparedCount != 1 || a.action(other, "bootstrap", Options{}) == nil {
		t.Fatal("prepared limit ignored")
	}
}
func TestUpgradePreservesDataWithoutEscalatingPermission(t *testing.T) {
	dir := sandbox(t)
	root := dir + "/repos/app"
	fixture(t, root)
	if e := os.WriteFile(root+"/arboretum.toml", []byte("[git]\nmax_worktrees=6\n[profiles.qa]\n"), 0600); e != nil {
		t.Fatal(e)
	}
	data := dir + "/data/arboretum"
	if e := os.MkdirAll(data, 0700); e != nil {
		t.Fatal(e)
	}
	db, e := sql.Open("sqlite", filepath.Join(data, "arboretum.db"))
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.Exec("CREATE TABLE approvals(root TEXT PRIMARY KEY,digest TEXT NOT NULL);")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec("INSERT INTO approvals VALUES(?, 'old-digest')", root); e != nil {
		t.Fatal(e)
	}
	db.Close()
	a := testEngine(t)
	if a.trusted(checkout(t, a, root)) == nil {
		t.Fatal("implicit durable permission")
	}
	if e = a.migrateLimits(); e != nil {
		t.Fatal(e)
	}
	if l, e := limits(root); e != nil || l.Worktrees != 6 {
		t.Fatal(l, e)
	}
	v := "4"
	if e = a.change(root, map[string]*string{"limits.worktrees": &v}); e != nil {
		t.Fatal(e)
	}
	if e = a.migrateLimits(); e != nil {
		t.Fatal(e)
	}
	if l, e := limits(root); e != nil || l.Worktrees != 4 {
		t.Fatal(l, e)
	}
}

func TestManualRemovalRequiresCurrentSnapshot(t *testing.T) {
	dir := sandbox(t)
	root := dir + "/repos/project"
	fixture(t, root)
	a := testEngine(t)
	primary := checkout(t, a, root)
	if e := a.action(primary, "up", Options{}); e == nil || strings.Contains(e.Error(), "trust") {
		t.Fatal("unexpected trust prompt", e)
	}
	if e := a.create(primary, "topic", Options{}); e != nil {
		t.Fatal(e)
	}
	x := checkout(t, a, "topic")
	if e := a.action(x, "reserve", Options{Agent: "other", Duration: time.Minute}); e != nil {
		t.Fatal(e)
	}
	if e := a.action(x, "destroy", Options{Confirm: x.Branch}); e == nil {
		t.Fatal("new reservation ignored")
	}
	v := "count"
	if e := a.change(root, map[string]*string{"display.sort": &v}); e == nil {
		t.Fatal("global change allowed under project")
	}
}

func TestIndexOnlyEditChangesConfirmation(t *testing.T) {
	path := sandbox(t)
	fixture(t, path)
	file := path + "/example"
	stage := func(content string) string {
		if err := os.WriteFile(file, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		id, e := git(path, "hash-object", "-w", "example")
		if e != nil {
			t.Fatal(e)
		}
		return id
	}
	first, second := stage("first"), stage("second")
	stage("worktree")
	revision := func(id string) string {
		if _, e := git(path, "update-index", "--add", "--cacheinfo", "100644,"+id+",example"); e != nil {
			t.Fatal(e)
		}
		r, _ := worktreeRevision(path)
		return r
	}
	if revision(first) == revision(second) {
		t.Fatal("changed index retained confirmation")
	}
}

func TestConcurrentCreationWithinLastSlot(t *testing.T) {
	dir := sandbox(t)
	root := dir + "/repos/project"
	fixture(t, root)
	a := testEngine(t)
	one := "1"
	if err := a.change(root, map[string]*string{"limits.worktrees": &one}); err != nil {
		t.Fatal(err)
	}
	primary := checkout(t, a, root)
	results := make(chan error, 2)
	for _, name := range []string{"a", "b"} {
		go func() { results <- a.create(primary, name, Options{}) }()
	}
	if (<-results == nil) == (<-results == nil) {
		t.Fatal("expected exactly one creation")
	}
	if x := checkout(t, a, root); x.LinkedCount != 1 {
		t.Fatal(x)
	}
}

func TestProbePermissionOnPrimary(t *testing.T) {
	dir := sandbox(t)
	root := dir + "/repos/app"
	fixture(t, root)
	if e := os.WriteFile(root+"/arboretum.toml", []byte("[primary]\nstatus=['touch','probe']\n"), 0600); e != nil {
		t.Fatal(e)
	}
	a := testEngine(t)
	x := checkout(t, a, root)
	probe := func(want bool) {
		a.inspect(&x)
		_, e := os.Stat(root + "/probe")
		if (e == nil) != want {
			t.Fatal("unexpected recipe execution", e)
		}
		if want {
			if e = os.Remove(root + "/probe"); e != nil {
				t.Fatal(e)
			}
		}
	}
	probe(false)
	if e := a.action(x, "trust", Options{Approve: true}); e != nil {
		t.Fatal(e)
	}
	probe(true)
	if e := a.action(x, "trust", Options{Revoke: true}); e != nil {
		t.Fatal(e)
	}
	probe(false)
}
