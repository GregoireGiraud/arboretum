package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

func openBrowser(address string) error {
	if _, e := exec.LookPath("wslview"); e == nil {
		return exec.Command("wslview", address).Run()
	}
	return exec.Command("xdg-open", address).Start()
}

//go:embed index.html
var page string

func (a *Engine) dashboard(mode string) error {
	port := a.cfg.Dashboard.Port
	if port == 0 {
		port = 8443
	}
	host := fmt.Sprintf("worktrees.localhost:%d", port)
	origin := "https://" + host
	sock := filepath.Join(a.dir, "dashboard.sock")
	if mode != "serve" {
		if mode != "" && mode != "status" && mode != "stop" {
			return errors.New("use dashboard [status|stop]")
		}
		conn, e := net.Dial("unix", sock)
		if e != nil && mode == "" {
			file, err := os.OpenFile(filepath.Join(a.dir, "dashboard.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
			if err != nil {
				return err
			}
			defer file.Close()
			bin, _ := os.Executable()
			cmd := exec.Command(bin, "dashboard", "serve")
			cmd.Stdout = file
			cmd.Stderr = file
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
			if err = cmd.Start(); err != nil {
				return err
			}
			for i := 0; i < 80; i++ {
				time.Sleep(100 * time.Millisecond)
				conn, e = net.Dial("unix", sock)
				if e == nil {
					break
				}
			}
		}
		if e != nil {
			return fmt.Errorf("dashboard unavailable, see %s/dashboard.log: %w", a.dir, e)
		}
		defer conn.Close()
		fmt.Fprintln(conn, mode+"!")
		var result string
		if e = json.NewDecoder(conn).Decode(&result); e != nil {
			return e
		}
		if mode == "" {
			return openBrowser(result)
		}
		fmt.Println(result)
		return nil
	}
	release, e := a.lock("dashboard")
	if e != nil {
		return e
	}
	defer release()
	cert, key := filepath.Join(a.dir, "dashboard.crt"), filepath.Join(a.dir, "dashboard.key")
	if _, e = os.Stat(cert); e != nil {
		if e = exec.Command("mkcert", "-cert-file", cert, "-key-file", key, "worktrees.localhost").Run(); e != nil {
			return e
		}
	}
	listener, e := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if e != nil {
		return e
	}
	defer listener.Close()
	os.Remove(sock)
	control, e := net.Listen("unix", sock)
	if e != nil {
		return e
	}
	defer control.Close()
	os.Chmod(sock, 0600)
	var tickets, sessions sync.Map
	mux := http.NewServeMux()
	tmpl := template.Must(template.New("home").Parse(page))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		deny := func() { http.Error(w, "Run arb dashboard to connect", 403) }
		if r.Host != host {
			deny()
			return
		}
		if r.URL.Path == "/login" {
			expiry, ok := tickets.LoadAndDelete(r.URL.Query().Get("ticket"))
			if !ok || time.Now().After(expiry.(time.Time)) {
				deny()
				return
			}
			token := rand.Text()
			sessions.Store(token, true)
			http.SetCookie(w, &http.Cookie{Name: "__Host-arb", Value: token, Secure: true, HttpOnly: true, Path: "/", SameSite: http.SameSiteStrictMode})
			http.Redirect(w, r, "/", 303)
			return
		}
		cookie, e := r.Cookie("__Host-arb")
		if e != nil {
			deny()
			return
		}
		if _, ok := sessions.Load(cookie.Value); !ok {
			deny()
			return
		}
		if r.Method == "GET" && r.URL.Path == "/" {
			tmpl.Execute(w, os.Getenv("ARB_VERIFY") == "1")
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != origin || r.Header.Get("Content-Type") != "application/json" {
			deny()
			return
		}
		cfg, err := config()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		// Each request sees a consistent preference snapshot.
		engine := *a
		engine.cfg = cfg
		a := &engine
		var input struct {
			Changes                              map[string]*string
			Approve, Revoke, DeleteBranch, Dirty bool
			Prepared                             bool
			Unpublished                          int
			Branch, Revision                     string
			Op, Path, ID, Head, Profile, Confirm string
			Skip, Stopped, ForceRelease          bool
			Owner                                string
			Until                                int64
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&input) != nil {
			deny()
			return
		}
		if input.Op == "settings" {
			if input.Path != "" {
				p, err := a.selectTree("", Options{Repo: input.Path}, true)
				if err != nil || p.Path != input.Path {
					deny()
					return
				}
			}
			if len(input.Changes) > 0 {
				if err := a.change(input.Path, input.Changes); err != nil {
					http.Error(w, err.Error(), 409)
					return
				}
			}
			prefs, err := a.settings(input.Path, false)
			if err != nil {
				http.Error(w, err.Error(), 409)
				return
			}
			if input.Path != "" {
				shared, err := project(input.Path)
				if err != nil {
					http.Error(w, err.Error(), 409)
					return
				}
				for k, v := range map[string]any{"git.base": shared.Git.Base, "web.primary_url": shared.Web.PrimaryURL, "environment.default_profile": shared.Environment.Default, "profiles": shared.Profiles, "primary": shared.Primary, "bootstrap": shared.Bootstrap, "clean": shared.Clean, "archive.paths": shared.Archive.Paths} {
					value, _ := json.Marshal(v)
					if string(value) != "null" && string(value) != `""` {
						prefs[k] = Preference{string(value), "arboretum.toml"}
					}
				}
			}
			json.NewEncoder(w).Encode(prefs)
			return
		}
		if input.Op == "list" {
			rows, e := a.entries()
			if e != nil {
				http.Error(w, e.Error(), 500)
				return
			}
			var jobs sync.WaitGroup
			slots := make(chan struct{}, 4)
			for i := range rows {
				slots <- struct{}{}
				jobs.Go(func() {
					defer func() { <-slots }()
					a.inspect(&rows[i])
					rows[i].Actions = availableActions(rows[i], "dashboard-"+digest(cookie.Value)[:10])
				})
			}
			jobs.Wait()
			json.NewEncoder(w).Encode(rows)
			return
		}
		if !strings.Contains(" up down release reserve cleanup destroy remove trust bootstrap create ", " "+input.Op+" ") || strings.ContainsAny(input.Op, " ") {
			deny()
			return
		}
		x, e := a.selectTree(input.Path, Options{}, false)
		if e != nil || x.ID != input.ID || x.Head != input.Head || (input.Op == "destroy" || input.Op == "remove") && (!input.Stopped || input.Prepared != x.Prepared || input.Unpublished != x.Unpublished || input.Revision != x.Revision || input.Dirty != x.Dirty || input.Owner != x.Agent || input.Until != x.Until) {
			deny()
			return
		}
		if input.Op == "release" && (!input.ForceRelease || input.Owner != x.Agent || input.Until != x.Until) {
			http.Error(w, "Refresh and confirm the current reservation override", 409)
			return
		}
		if input.Op == "create" {
			if x.Kind != "Primary" {
				deny()
				return
			}
			e = a.create(x, input.Branch, Options{})
		} else {
			agent := "dashboard-" + digest(cookie.Value)[:10]
			d, _ := time.ParseDuration(a.cfg.Reservation.Duration)
			e = a.action(x, input.Op, Options{Approve: input.Approve, Revoke: input.Revoke, DeleteBranch: input.DeleteBranch, Agent: agent, Duration: d, ForceRelease: input.ForceRelease, Profile: input.Profile, Confirm: input.Confirm, Apply: input.Skip})
		}
		if e != nil {
			http.Error(w, e.Error(), 409)
			return
		}
		fmt.Fprint(w, "{}")
	})
	server := http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	done := make(chan struct{})
	go func() {
		for {
			c, e := control.Accept()
			if e != nil {
				return
			}
			c.SetReadDeadline(time.Now().Add(time.Second))
			var command string
			fmt.Fscanln(c, &command)
			switch command {
			case "stop!":
				server.Shutdown(context.Background())
				json.NewEncoder(c).Encode("Stopped")
				c.Close()
				close(done)
				return
			case "!":
				ticket := rand.Text()
				tickets.Store(ticket, time.Now().Add(time.Minute))
				json.NewEncoder(c).Encode(origin + "/login?ticket=" + ticket)
			case "status!":
				json.NewEncoder(c).Encode(origin)
			}
			c.Close()
		}
	}()
	e = server.ServeTLS(listener, cert, key)
	if errors.Is(e, http.ErrServerClosed) {
		<-done
		return nil
	}
	return e
}

func availableActions(x Entry, owner string) []string {
	ops := []string{}
	if x.ID == "" || x.Prunable != "" {
		return ops
	}
	if x.Agent != "" {
		ops = append(ops, "release")
	} else {
		ops = append(ops, "reserve")
	}
	if x.Kind == "Primary" {
		ops = append(ops, "create")
	}
	if x.Recipes || x.Trusted {
		ops = append(ops, "trust")
	}
	if x.Trusted && (x.Agent == "" || x.Agent == owner) {
		if x.CanPrepare && !x.Prepared {
			ops = append(ops, "bootstrap")
		}
		if x.CanStart {
			ops = append(ops, "up")
		}
		if x.CanStop {
			ops = append(ops, "down")
		}
	}
	if x.Kind == "Linked" && !x.Locked {
		ops = append(ops, "cleanup")
		if !x.Dirty && (x.Agent == "" || x.Agent == owner) {
			ops = append(ops, "remove")
		}
		ops = append(ops, "destroy")
	}
	return ops
}
