// Package testtool is what the tests of the packages share to ask for a tool of a toolchain.
package testtool

import (
	"os"
	"os/exec"
	"testing"
)

// Need ends the test when tool is not on PATH, as Unavailable does, except in a job that does not install the tool, where it skips
// (see required).
//
// A test that no CI job with its tool runs keeps a skip of its own and does not call Need.
func Need(t testing.TB, tool string) {
	t.Helper()
	if _, err := exec.LookPath(tool); err != nil {
		skip := t.Skipf
		if required(tool, os.Getenv("CI"), os.Getenv("GITHUB_JOB")) {
			skip = t.Fatalf
		}
		skip("%s is not on PATH: %v", tool, err)
	}
}

// Unavailable ends a test that cannot run because something it needs failed or is missing (a command, a step such as `dart pub get`).
// A local run skips it (no network, no git checkout). When the environment variable CI is set, a skip would go unnoticed (CI runs
// without -v), so the test fails instead.
func Unavailable(t testing.TB, format string, args ...any) {
	t.Helper()
	end := t.Skipf
	if failsIn(os.Getenv("CI")) {
		end = t.Fatalf
	}
	end(format, args...)
}

// failsIn is the rule of Unavailable and Need: ci is the value of the environment variable CI.
func failsIn(ci string) bool { return ci != "" }

// required tells whether a missing tool fails the test. job is the id of the job of .github/workflows/ci.yml (GITHUB_JOB). The go
// job runs the tests of every package and installs no Dart: the Dart tests skip there and run in the dart job, which picks them by
// package (harness/rt/dart) or by `Dart` in their name (harness/truth, harness/scale, harness/programs, harness/programs/darttake;
// scripts/ci/dart.sh).
func required(tool, ci, job string) bool {
	return failsIn(ci) && !(tool == "dart" && job == "go")
}
