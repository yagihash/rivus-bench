package truth

import (
	"runtime"
	"testing"
)

func TestWorkers(t *testing.T) {
	old := JobsFlag
	defer func() { JobsFlag = old }()
	JobsFlag = 0
	t.Setenv(JobsEnv, "")
	t.Setenv("CI", "true")
	if got := Workers(); got != runtime.NumCPU() {
		t.Errorf("default in CI = %d, want NumCPU", got)
	}
	t.Setenv("CI", "")
	if got, want := Workers(), min(runtime.NumCPU(), 4); got != want {
		t.Errorf("local default = %d, want %d", got, want)
	}
	t.Setenv("CI", "true")
	t.Setenv(JobsEnv, "3")
	if got := Workers(); got != 3 {
		t.Errorf("env = %d, want 3", got)
	}
	t.Setenv(JobsEnv, "junk")
	if got := Workers(); got != runtime.NumCPU() {
		t.Errorf("bad env = %d, want NumCPU", got)
	}
	t.Setenv(JobsEnv, "3")
	t.Setenv("CI", "")
	JobsFlag = 5
	if got := Workers(); got != 5 {
		t.Errorf("flag = %d, want 5 (the flag overrides the env var)", got)
	}
}
