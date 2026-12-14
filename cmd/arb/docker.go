package main

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// Read only containers explicitly associated with this checkout.
func dockerMemory(id, path string) int64 {
	if id == "" {
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	raw, e := exec.CommandContext(ctx, "docker", "ps", "-q", "--filter", "label=dev.arboretum.id="+id).Output()
	if e == nil && len(raw) == 0 {
		raw, e = exec.CommandContext(ctx, "docker", "ps", "-q", "--filter", "label=com.docker.compose.project.working_dir="+path).Output()
	}
	if e != nil || len(raw) == 0 {
		return 0
	}
	args := append([]string{"stats", "--no-stream", "--format", "{{.MemUsage}}"}, strings.Fields(string(raw))...)
	raw, e = exec.CommandContext(ctx, "docker", args...).Output()
	if e != nil {
		return 0
	}
	var total int64
	for _, line := range strings.Split(string(raw), "\n") {
		value, _, _ := strings.Cut(line, " / ")
		for _, unit := range []struct {
			name string
			size float64
		}{{"GiB", 1 << 30}, {"MiB", 1 << 20}, {"KiB", 1 << 10}, {"B", 1}} {
			if strings.HasSuffix(value, unit.name) {
				n, _ := strconv.ParseFloat(strings.TrimSuffix(value, unit.name), 64)
				total += int64(n * unit.size)
				break
			}
		}
	}
	return total
}
