package main

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestDashboardScheduling(t *testing.T) {
	var queue dashboardQueue
	gate := make(chan struct{})
	submit := func(path, repo, op string) (jobStatus, error) {
		x := Entry{Primary: repo}
		x.Path = path
		return queue.submit("owner", x, dashboardRequest{Op: op}, func(dashboardRequest) error { <-gate; return nil })
	}
	for _, tc := range []struct{ path, repo, op, state string }{
		{"a", "one", "destroy", "running"},
		{"b", "one", "cleanup", "queued"},
		{"c", "two", "up", "running"},
		{"d", "three", "bootstrap", "running"},
		{"e", "four", "down", "queued"},
	} {
		j, err := submit(tc.path, tc.repo, tc.op)
		if err != nil || j.State != tc.state {
			t.Errorf("%s: %v %v", tc.path, j, err)
		}
	}
	if _, err := submit("a", "one", "up"); err == nil {
		t.Error("conflicting action accepted")
	}
	close(gate)
	queue.workers.Wait()
	for _, j := range queue.status("owner") {
		if j.State != "completed" {
			t.Errorf("not drained: %v", j)
		}
	}
}

func TestDashboardStop(t *testing.T) {
	var q dashboardQueue
	gate := make(chan struct{})
	for _, path := range []string{"a", "b"} {
		x := Entry{Primary: "repo"}
		x.Path = path
		_, err := q.submit("owner", x, dashboardRequest{Op: "destroy"}, func(dashboardRequest) error {
			if path == "b" {
				t.Error("queued action started")
			}
			<-gate
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	done := make(chan struct{})
	go func() { q.stop(); close(done) }()
	deadline := time.Now().Add(time.Second)
	for len(q.status("owner")) > 1 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	select {
	case <-done:
		t.Error("stop did not wait")
	default:
	}
	close(gate)
	<-done
	if _, err := q.submit("owner", Entry{}, dashboardRequest{}, nil); err == nil {
		t.Fatal("submission after shutdown")
	}
}

func TestDashboardArchiveRetry(t *testing.T) {
	var q dashboardQueue
	x := Entry{}
	x.Path = "target"
	req := dashboardRequest{Op: "destroy", Revision: "original"}
	j, err := q.submit("owner", x, req, func(dashboardRequest) error { return errors.New("archive failed: test") })
	if err != nil {
		t.Fatal(err)
	}
	q.workers.Wait()
	req.Retry = j.Key
	req.Revision = "different"
	if _, err = q.submit("other", x, req, nil); err == nil {
		t.Fatal("cross-session retry")
	}
	_, err = q.submit("owner", x, req, func(r dashboardRequest) error {
		if r.Revision != "original" || r.Retry != j.Key {
			t.Error("lost original confirmation")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	q.workers.Wait()
	if _, err = q.submit("owner", x, req, nil); err == nil {
		t.Fatal("retry replayed")
	}
}

func TestDashboardRevalidatesAfterWaiting(t *testing.T) {
	root := sandbox(t) + "/repos/project"
	fixture(t, root)
	a := testEngine(t)
	if err := a.create(checkout(t, a, root), "topic", Options{}); err != nil {
		t.Fatal(err)
	}
	x := checkout(t, a, "topic")
	req := dashboardRequest{Op: "destroy", Path: x.Path, Head: x.Head, ID: x.ID, Revision: x.Revision, Confirm: x.Branch, Stopped: true, Unpublished: x.Unpublished}
	for _, key := range []string{x.Path, "repo:" + root} {
		unlock, err := a.lock(key)
		if err != nil {
			t.Fatal(err)
		}
		err = a.executeDashboard(req, "dashboard")
		unlock()
		if err == nil || err.Error() != "operation in progress" {
			t.Fatalf("expected CLI lock, got %v", err)
		}
	}
	if err := a.action(x, "reserve", Options{Agent: "other", Duration: time.Minute}); err != nil {
		t.Fatal(err)
	}
	if err := a.executeDashboard(req, "dashboard"); err == nil {
		t.Fatal("reservation ignored")
	}
	if _, err := git(x.Path, "-c", "user.name=Demo", "-c", "user.email=demo@example.org", "commit", "--allow-empty", "-m", "change"); err != nil {
		t.Fatal(err)
	}
	if err := a.executeDashboard(req, "dashboard"); err == nil || err.Error() != "checkout changed, refresh and confirm again" {
		t.Fatal("HEAD change ignored", err)
	}
}

func TestArchiveConfirmationRejectsChangedEvidence(t *testing.T) {
	root := sandbox(t) + "/repos/project"
	fixture(t, root)
	a := testEngine(t)
	if err := a.create(checkout(t, a, root), "topic", Options{}); err != nil {
		t.Fatal(err)
	}
	x := checkout(t, a, "topic")
	if err := os.WriteFile(root+"/arboretum.toml", []byte("[archive]\npaths = ['..']\n"), 0600); err != nil {
		t.Fatal(err)
	}
	x = checkout(t, a, "topic")
	req := dashboardRequest{Op: "destroy", Path: x.Path, Head: x.Head, ID: x.ID, Revision: x.Revision, Confirm: x.Branch, Stopped: true, Unpublished: x.Unpublished}
	var q dashboardQueue
	run := func(r dashboardRequest) error { return a.executeDashboard(r, "owner") }
	j, err := q.submit("owner", x, req, run)
	if err != nil {
		t.Fatal(err)
	}
	q.workers.Wait()
	if result := q.status("owner")[0]; !result.Retryable {
		t.Fatalf("expected archive failure: %+v", result)
	}
	if err := os.WriteFile(x.Path+"/new", []byte("preserve"), 0600); err != nil {
		t.Fatal(err)
	}
	req.Retry = j.Key
	if _, err = q.submit("owner", x, req, run); err != nil {
		t.Fatal(err)
	}
	q.workers.Wait()
	if result := q.status("owner")[1]; !strings.Contains(result.Error, "changed") {
		t.Fatalf("expected stale confirmation: %+v", result)
	}
	if _, err = os.Stat(x.Path + "/new"); err != nil {
		t.Fatal(err)
	}
}
