package main

import (
	"crypto/rand"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"
)

type dashboardRequest struct {
	Changes                                                               map[string]*string
	Approve, Revoke, DeleteBranch, Dirty, Prepared, Stopped, ForceRelease bool
	Unpublished                                                           int
	Branch, Revision, Op, Path, ID, Head, Profile, Confirm, Owner, Retry  string
	Until                                                                 int64
}

type jobStatus struct {
	Key, Path, Branch, Op, State, Error string
	Retryable                           bool
}

type dashboardJob struct {
	jobStatus
	owner, repository string
	request           dashboardRequest
	expires           time.Time
	run               func(dashboardRequest) error
}

type dashboardQueue struct {
	mu       sync.Mutex
	jobs     []*dashboardJob
	active   int
	stopping bool
	workers  sync.WaitGroup
}

func (q *dashboardQueue) prune() {
	now := time.Now()
	q.jobs = slices.DeleteFunc(q.jobs, func(j *dashboardJob) bool { return !j.expires.IsZero() && now.After(j.expires) })
}

func (q *dashboardQueue) status(owner string) []jobStatus {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.prune()
	statuses := []jobStatus{}
	for _, j := range q.jobs {
		if j.owner == owner || j.expires.IsZero() {
			statuses = append(statuses, j.jobStatus)
		}
	}
	return statuses
}

func (q *dashboardQueue) submit(owner string, x Entry, req dashboardRequest, run func(dashboardRequest) error) (jobStatus, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.prune()
	if q.stopping {
		return jobStatus{}, errors.New("dashboard queue unavailable")
	}
	pending := 0
	var retry *dashboardJob
	for _, j := range q.jobs {
		if j.expires.IsZero() {
			pending++
		}
		if j.Path == x.Path && j.expires.IsZero() {
			return jobStatus{}, errors.New("worktree busy")
		}
		if req.Retry != "" && j.Key == req.Retry && j.owner == owner && j.Retryable {
			retry = j
		}
	}
	if pending >= 256 {
		return jobStatus{}, errors.New("dashboard queue full")
	}
	if req.Retry != "" {
		if retry == nil || retry.Path != x.Path || req.Op != "destroy" {
			return jobStatus{}, errors.New("archive confirmation expired")
		}
		req = retry.request
		req.Retry = retry.Key
		retry.Retryable = false
	}
	j := &dashboardJob{jobStatus: jobStatus{Key: rand.Text(), Path: x.Path, Branch: x.Branch, Op: req.Op, State: "queued"}, owner: owner, request: req, run: run}
	switch req.Op {
	case "destroy", "remove", "cleanup", "create", "bootstrap":
		j.repository = x.Primary
	case "up":
		if x.Kind != "Primary" && !x.Prepared {
			j.repository = x.Primary
		}
	}
	q.jobs = append(q.jobs, j)
	q.schedule()
	return j.jobStatus, nil
}

// Called with mu held. Skip occupied repositories without consuming a worker.
func (q *dashboardQueue) schedule() {
	if q.stopping {
		return
	}
	occupied := map[string]bool{}
	for _, j := range q.jobs {
		if j.State == "running" {
			occupied[j.repository] = true
		}
	}
	for _, j := range q.jobs {
		if q.active >= 3 {
			return
		}
		if j.State != "queued" || j.repository != "" && occupied[j.repository] {
			continue
		}
		occupied[j.repository] = true
		j.State = "running"
		q.active++
		q.workers.Go(func() {
			err := j.run(j.request)
			q.mu.Lock()
			defer q.mu.Unlock()
			q.active--
			j.run = nil
			j.State = "completed"
			j.expires = time.Now().Add(2 * time.Minute)
			if err != nil {
				j.State = "failed"
				j.Error = err.Error()
				j.Retryable = j.Op == "destroy" && j.request.Retry == "" && strings.HasPrefix(j.Error, "archive failed:")
			}
			q.schedule()
		})
	}
}

func (q *dashboardQueue) stop() {
	q.mu.Lock()
	q.stopping = true
	q.jobs = slices.DeleteFunc(q.jobs, func(j *dashboardJob) bool { return j.State == "queued" })
	q.mu.Unlock()
	q.workers.Wait()
}

func (a *Engine) executeDashboard(input dashboardRequest, agent string) error {
	x, err := a.selectTree(input.Path, Options{}, false)
	if err != nil || x.Path != input.Path || x.ID != input.ID || x.Head != input.Head {
		return errors.New("checkout changed, refresh and confirm again")
	}
	switch input.Op {
	case "remove", "destroy", "cleanup":
		if (input.Op != "cleanup" && !input.Stopped) || x.Locked || input.Prepared != x.Prepared || input.Unpublished != x.Unpublished || input.Revision != x.Revision || input.Dirty != x.Dirty || input.Owner != x.Agent || input.Until != x.Until || input.Confirm != confirmation(x) {
			return errors.New("checkout or reservation changed, review before removing")
		}
	case "release":
		if !input.ForceRelease || input.Owner != x.Agent || input.Until != x.Until {
			return errors.New("refresh and confirm the current reservation override")
		}
	case "create":
		if x.Kind != "Primary" {
			return errors.New("creation requires Primary")
		}
		return a.create(x, input.Branch, Options{})
	}
	d, _ := time.ParseDuration(a.cfg.Reservation.Duration)
	return a.action(x, input.Op, Options{Approve: input.Approve, Revoke: input.Revoke, DeleteBranch: input.DeleteBranch, Agent: agent, Duration: d, ForceRelease: input.ForceRelease, Profile: input.Profile, Confirm: input.Confirm, Apply: input.Retry != ""})
}
