package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSessionHook(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_DATA_HOME", dir+"/data")
	t.Setenv("PATH", dir+":/usr/bin:/bin")
	primary := dir + "/primary"
	linked := dir + "/linked"
	hook, err := filepath.Abs("../../plugins/arboretum/hooks/bash/arboretum.sh")
	if err != nil {
		t.Fatal(err)
	}
	run := func(cwd, format string) string {
		t.Helper()
		cmd := exec.Command("bash", hook, format)
		input, _ := json.Marshal(map[string]string{"cwd": cwd})
		cmd.Stdin = strings.NewReader(string(input))
		start := time.Now()
		out, err := cmd.Output()
		if err != nil || time.Since(start) >= 2*time.Second {
			t.Fatalf("hook failed or over budget: %s %v", out, err)
		}
		var reply struct {
			AdditionalContext  string
			HookSpecificOutput struct{ AdditionalContext string }
		}
		if err := json.Unmarshal(out, &reply); err != nil {
			t.Fatal(err)
		}
		if format == "--codex" && reply.AdditionalContext != "" {
			t.Fatal("unexpected top-level Codex context")
		}
		return reply.HookSpecificOutput.AdditionalContext
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	if run(dir, "") != "" {
		t.Fatal("outside a repository")
	}
	_, err = git(dir, "init", "-b", "main", "primary")
	must(err)
	if run(primary, "") == "" {
		t.Fatal("missing context without project configuration")
	}
	must(os.WriteFile(primary+"/arboretum.toml", nil, 0600))
	if !strings.Contains(run(primary, "--codex"), "missing from PATH") {
		t.Fatal("missing binary fallback")
	}
	_, err = git(primary, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-m", "fixture")
	must(err)
	_, err = git(primary, "worktree", "add", "-b", "review", linked)
	must(err)
	if run(linked, "") == "" {
		t.Fatal("no context for external checkout")
	}
	gitdir, err := git(linked, "rev-parse", "--absolute-git-dir")
	must(err)
	must(os.WriteFile(gitdir+"/arboretum-id", []byte("fixture"), 0600))
	for _, script := range []string{"exit 1", "exec sleep 4"} {
		must(os.WriteFile(dir+"/arb", []byte("#!/bin/sh\n"+script+"\n"), 0700))
		if !strings.Contains(run(linked, ""), "arb check") {
			t.Fatal("expected failure fallback")
		}
	}
	must(os.Remove(dir + "/arb"))
	exe, err := os.Executable()
	must(err)
	t.Setenv("ARB_TEST_EXE", exe)
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	must(os.WriteFile(dir+"/arb", []byte("#!/bin/sh\nif [ \"$1\" = --version ]; then echo arb version test; exit; fi\n[ \"$1\" = context ] || exit 1\nexec \"$ARB_TEST_EXE\" -test.run=^TestContextProcess$ | sed '/^PASS$/d'\n"), 0700))
	for _, format := range []string{"", "--codex"} {
		for _, path := range []string{primary, linked} {
			msg := run(path, format)
			if !strings.Contains(msg, "arb version test") || !strings.Contains(msg, "Primary") || !strings.Contains(msg, "BUSY") || !strings.Contains(msg, "Linked") {
				t.Fatal(msg)
			}
		}
	}
	if _, err := os.Stat(dir + "/data"); !os.IsNotExist(err) {
		t.Fatal("hook initialized persistent state")
	}
	t.Setenv("WT_ROOTS", primary)
	t.Setenv("WT_HOME", dir+"/managed")
	a, err := connect()
	must(err)
	defer a.db.Close()
	p, err := a.selectTree("", Options{}, true)
	must(err)
	must(a.create(p, "reserved", Options{GitOnly: true}))
	x, err := a.selectTree("reserved", Options{}, false)
	must(err)
	must(a.action(x, "reserve", Options{Agent: "agent-1", Duration: time.Minute}))
	if msg := run(primary, "--codex"); !strings.Contains(msg, "agent-1") {
		t.Fatal(msg)
	}
	if err := a.action(x, "release", Options{ForceRelease: true}); err == nil {
		t.Fatal("stale override released a new reservation")
	}
	current, err := a.selectTree("reserved", Options{}, false)
	must(err)
	must(a.action(current, "release", Options{ForceRelease: true}))
	t.Setenv("XDG_CONFIG_HOME", dir+"/config")
	must(a.toggle("exclude", primary))
	if run(primary, "") != "" || run(linked, "") != "" {
		t.Fatal("excluded repository leaked into hook")
	}
}

func TestContextProcess(t *testing.T) {
	if os.Getenv("ARB_TEST_EXE") != "" {
		if err := sessionContext(); err != nil {
			t.Fatal(err)
		}
	}
}
