package truth

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Every way of running a driver names the time limit when the limit ended the process, and only then.
func TestDriverTimeoutIsNamed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake drivers are shell scripts")
	}
	// fake writes a script named dart, which is also the `dart` that dartFlowsCalls finds on PATH.
	fake := func(t *testing.T, body string) string {
		dir := t.TempDir()
		bin := filepath.Join(dir, "dart")
		if err := os.WriteFile(bin, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		return bin
	}
	paths := []struct {
		name string
		run  func(bin string) error
	}{
		{"drive", func(bin string) error { _, err := drive(bin); return err }},
		{"go flow check", func(bin string) error { _, _, err := goFlowsEnv(bin, []int{1}, "", nil); return err }},
		{"dart flow check", func(string) error { _, _, _, err := dartFlowsCalls("x.dill", []int{1}, "", false); return err }},
		{"rust flow check", func(bin string) error { _, _, _, err := rustFlowsCalls(bin, []int{1}, "", false); return err }},
	}
	for _, p := range paths {
		t.Run(p.name+"/past the limit", func(t *testing.T) {
			bin := fake(t, "exec sleep 30")
			old := driveTimeout
			driveTimeout = 200 * time.Millisecond
			t.Cleanup(func() { driveTimeout = old })
			err := p.run(bin)
			if err == nil || !strings.Contains(err.Error(), "timed out after 200ms") {
				t.Fatalf("got %v, want an error that names the limit", err)
			}
		})
		t.Run(p.name+"/killed for another reason", func(t *testing.T) {
			err := p.run(fake(t, "kill -KILL $$"))
			if err == nil || !strings.Contains(err.Error(), "signal: killed") || strings.Contains(err.Error(), "timed out") {
				t.Fatalf("got %v, want the process's own error", err)
			}
		})
	}
}
