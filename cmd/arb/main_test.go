package main

import "testing"

func TestTopology(t *testing.T) {
	rows := parse("worktree /a b\x00HEAD abc\x00branch refs/heads/topic/x\x00\x00worktree /linked\x00HEAD def\x00detached\x00")
	if len(rows) != 2 || rows[0].Branch != "topic/x" || rows[1].Project != "a b" || rows[1].Branch != "(detached)" || rows[1].Kind != "Linked" {
		t.Fatal(rows)
	}
}
