package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLifecycle(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_DATA_HOME", dir+"/data")
	t.Setenv("WT_ROOTS", dir+"/primary")
	t.Setenv("WT_HOME", dir+"/linked")
	if _, e := git(dir, "init", "-b", "main", "primary"); e != nil {
		t.Fatal(e)
	}
	if _, e := git(dir+"/primary", "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "fixture", "--allow-empty"); e != nil {
		t.Fatal(e)
	}
	a, e := connect()
	if e != nil {
		t.Fatal(e)
	}
	defer a.db.Close()
	primary, e := a.selectTree("", Options{}, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = a.action(primary, "destroy", Options{Confirm: "main"}); e == nil {
		t.Fatal("primary not protected")
	}
	if e = a.create(primary, "topic/test", Options{GitOnly: true}); e != nil {
		t.Fatal(e)
	}
	x, e := a.selectTree("topic/test", Options{}, false)
	if e != nil || !x.Managed {
		t.Fatal(x, e)
	}
	if e = a.action(x, "reserve", Options{Agent: "one", Duration: time.Minute}); e != nil {
		t.Fatal(e)
	}
	if e = a.action(x, "reserve", Options{Agent: "two", Duration: time.Minute}); e == nil {
		t.Fatal("duplicate lease")
	}
	if e = a.action(x, "release", Options{}); e != nil {
		t.Fatal(e)
	}
	unlock, e := a.lock(x.Path)
	if e != nil {
		t.Fatal(e)
	}
	if e = a.action(x, "release", Options{}); e == nil {
		t.Fatal("lock bypass")
	}
	unlock()
	evidence := x.Path + "/.verify/evidence"
	if e = os.MkdirAll(evidence, 0700); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(evidence+"/proof", []byte("proof"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = a.action(x, "remove", Options{Confirm: x.Branch}); e == nil {
		t.Fatal("dirty checkout removed")
	}
	if e = a.action(x, "destroy", Options{Confirm: x.Branch}); e != nil {
		t.Fatal(e)
	}
	paths, _ := filepath.Glob(dir + "/data/arboretum/archives/*/*/*/0/proof")
	if len(paths) != 1 {
		t.Fatal(paths)
	}
	if _, e = git(primary.Path, "show-ref", "--verify", "refs/heads/main"); e != nil {
		t.Fatal(e)
	}
}
