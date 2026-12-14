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
	for _, agent := range []string{"", "two"} {
		if err := a.action(x, "release", Options{Agent: agent}); err == nil {
			t.Fatal("non-owner released reservation")
		}
	}
	if e = a.action(x, "release", Options{Agent: "one"}); e != nil {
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

func TestApprovalAndProfileRecovery(t *testing.T) {
	dir := t.TempDir()
	root := dir + "/app"
	t.Setenv("HOME", dir)
	t.Setenv("XDG_DATA_HOME", dir+"/data")
	t.Setenv("WT_ROOTS", root)
	t.Setenv("WT_HOME", dir+"/linked")
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := git(dir, "init", "-b", "main", "app")
	must(err)
	must(os.WriteFile(root+"/arboretum.toml", []byte("[profiles.qa]\n[profiles.web]\ndepends_on=['qa']\n"), 0600))
	recipe := "arb-bootstrap:\n\t@echo bootstrap >> operations\narb-up arb-down:\n\t@echo $@-$(ARB_PROFILE) >> operations\narb-status:\n\t@echo '{\"state\":\"stopped\"}'\narb-clean:\n\t@echo clean >> operations\n"
	must(os.WriteFile(root+"/Makefile", []byte(recipe), 0600))
	_, err = git(root, "add", ".")
	must(err)
	_, err = git(root, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "fixture")
	must(err)
	a, err := connect()
	must(err)
	defer a.db.Close()
	primary, err := a.selectTree("", Options{}, true)
	must(err)
	if err = a.create(primary, "sandbox", Options{}); err == nil {
		t.Fatal("unapproved recipe executed")
	}
	x, err := a.selectTree("sandbox", Options{}, false)
	must(err)
	hash, err := fingerprint(primary)
	must(err)
	must(a.action(primary, "trust", Options{Confirm: hash}))
	must(a.action(x, "up", Options{Profile: "web"}))
	must(a.action(x, "down", Options{}))
	must(os.WriteFile(x.Path+"/.gitignore", []byte("compose.override.yaml\n.make/local.*.mk\n.make/*.sh\n.verify/\n"), 0600))
	must(os.MkdirAll(x.Path+"/.make", 0700))
	must(os.MkdirAll(x.Path+"/backend/.make", 0700))
	for _, path := range []string{"compose.override.yaml", ".make/local.dev.mk", ".make/recipe.sh", "backend/compose.override.yaml", "backend/.make/local.dev.mk"} {
		file := x.Path + "/" + path
		must(os.WriteFile(file, []byte("first"), 0600))
		if a.trusted(x) == nil {
			t.Fatal("new override accepted")
		}
		hash, err := fingerprint(x)
		must(err)
		must(a.action(x, "trust", Options{Confirm: hash}))
		must(os.WriteFile(file, []byte("changed"), 0600))
		if a.trusted(x) == nil {
			t.Fatal("modified override accepted")
		}
		must(os.Remove(file))
	}
	must(os.MkdirAll(x.Path+"/.verify", 0700))
	must(os.WriteFile(x.Path+"/.verify/runtime", []byte("runtime"), 0600))
	must(a.trusted(x))
	must(os.Remove(x.Path + "/.verify/runtime"))
	must(os.Remove(x.Path + "/.gitignore"))
	data, err := os.ReadFile(root + "/operations")
	must(err)
	if string(data) != "bootstrap\narb-up-qa\narb-up-web\narb-down-web\narb-down-qa\n" {
		t.Fatal(string(data))
	}
	must(os.WriteFile(x.Path+"/Makefile", []byte(recipe+"# change\n"), 0600))
	if a.action(x, "up", Options{}) == nil {
		t.Fatal("changed linked recipe accepted")
	}
	must(os.WriteFile(x.Path+"/Makefile", []byte(recipe), 0600))
	must(a.action(x, "remove", Options{Confirm: x.Branch}))
}

func TestReviewEligibility(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	_, err := git(dir, "init", "-b", "main")
	if err != nil {
		t.Fatal(err)
	}
	_, err = git(dir, "remote", "add", "origin", "https://github.com/example/project")
	if err != nil {
		t.Fatal(err)
	}
	for _, cli := range []string{"gh", "glab"} {
		if err = os.WriteFile(filepath.Join(dir, cli), []byte("#!/bin/sh\necho \"$REVIEW_RESPONSE\"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		host, response string
		eligible       bool
	}{
		{"github.com", `[{"state":"CLOSED","headRefOid":"abc"}]`, true},
		{"github.com", `[{"state":"MERGED","headRefOid":"old"}]`, false},
		{"github.com", `[{"state":"OPEN","headRefOid":"abc"}]`, false},
		{"github.com", `[{"state":"MERGED","headRefOid":"abc","isCrossRepository":true}]`, false},
		{"gitlab.com", `[{"state":"merged","sha":"abc","source_project_id":3,"target_project_id":3}]`, true},
		{"gitlab.com", `[{"state":"closed","sha":"abc","source_project_id":2,"target_project_id":3}]`, false},
		{"gitlab.com", `[]`, false},
	} {
		_, err = git(dir, "remote", "set-url", "origin", "https://"+tc.host+"/example/project")
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("REVIEW_RESPONSE", tc.response)
		x := Entry{Tree: Tree{Branch: "feature/search", Head: "abc"}, Primary: dir}
		forge(&x)
		if (x.Reason == "eligible") != tc.eligible {
			t.Errorf("%s: %s", tc.response, x.Reason)
		}
	}
}
