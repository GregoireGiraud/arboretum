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

func TestPreviewURL(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://abc.cedar.localhost:3000/": true, "http://localhost:56609/": true, "http://127.0.0.1:8080/": true,
		"http://localhost/": false, "http://abc.cedar.localhost:3000/": false, "https://example.com/": false,
		"http://user@localhost:80/": false, "ftp://localhost:21/": false,
	} {
		if previewURL(raw) != want {
			t.Error(raw, !want)
		}
	}
}

func TestGitSupported(t *testing.T) {
	for version, ok := range map[string]bool{"git version 2.34.1": false, "git version 2.36.0": true, "git version 2.56.1.windows.1": true, "git version 3.0.0": true, "nonsense": false} {
		if (gitSupported(version) == nil) != ok {
			t.Error(version)
		}
	}
}
