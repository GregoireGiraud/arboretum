package main

import "testing"

func TestTopology(t *testing.T) {
	rows := parse("worktree /a b\x00HEAD abc\x00branch refs/heads/topic/x\x00\x00worktree /linked\x00HEAD def\x00detached\x00")
	if len(rows) != 2 || rows[0].Branch != "topic/x" || rows[1].Project != "a b" || rows[1].Branch != "(detached)" || rows[1].Kind != "Linked" {
		t.Fatal(rows)
	}
}

func TestProfileGraph(t *testing.T) {
	c := Project{Profiles: map[string]Profile{"qa": {}, "web": {Depends: []string{"qa"}}}}
	names, err := order(c, "web")
	if err != nil || len(names) != 2 || names[0] != "qa" || names[1] != "web" {
		t.Fatal(names, err)
	}
	c.Profiles["qa"] = Profile{Depends: []string{"web"}}
	if _, err := order(c, "web"); err == nil {
		t.Fatal("cycle accepted")
	}
}
