package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func availability(x Entry) string {
	if x.Dirty || x.Locked || x.Agent != "" || time.Now().Unix()-x.Activity < 30 {
		return "BUSY"
	}
	return "FREE"
}

func sessionContext() error {
	root, err := git(".", "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = expand("~/.local/share")
	}
	path := filepath.Join(data, "arboretum", "arboretum.db")
	a := Engine{cfg: Config{Roots: []string{root}}, contextOnly: true}
	if _, err := os.Stat(path); err == nil {
		u := url.URL{Scheme: "file", Path: path, RawQuery: "mode=ro"}
		a.db, err = sql.Open("sqlite", u.String())
		if err != nil {
			return err
		}
		defer a.db.Close()
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	rows, err := a.entries()
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return errors.New("no local checkouts")
	}
	recommendation := "Use a separate Linked checkout."
	if availability(rows[0]) == "FREE" {
		recommendation = "Primary is available."
	}
	var parts []string
	for i, x := range rows {
		if i == 8 {
			parts = append(parts, fmt.Sprintf("%d more (arb check)", len(rows)-i))
			break
		}
		line := fmt.Sprintf("%s %.60q %s", x.Kind, x.Branch, availability(x))
		if x.Agent != "" {
			line += fmt.Sprintf(" reserved by %.40q until %s", x.Agent, time.Unix(x.Until, 0).UTC().Format("15:04 UTC"))
		}
		if x.Kind == "Linked" && !x.Managed {
			line += " (unmanaged)"
		}
		parts = append(parts, line)
	}
	fmt.Println(strings.Join(parts, " · ") + ". " + recommendation)
	return nil
}
