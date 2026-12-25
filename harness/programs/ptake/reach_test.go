package ptake

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/rt/go/prog"
)

// writeTree writes the program.json of a program without files and the reach.json of each language of reach.
func writeTree(t *testing.T, reach map[string]string) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, data string) {
		f := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for lang, r := range reach {
		write("programs/"+lang+"/p/program.json", "{}")
		write("templates/"+lang+"/programs/p/reach.json", r)
	}
	return root
}

// reachJSON is a reach.json that declares the contexts of declared and has one entry s--a--b that names those of named.
func reachJSON(declared, named string, reached bool) string {
	r := "false"
	if reached {
		r = "true"
	}
	return `{"scenarios":["s"],"uses":{"ctxs":[` + declared + `]},"reach":[{"scenario":"s","from":"a","to":"b","reached":` + r + `,"ctxs":[` + named + `]}]}`
}

// takeErr checks what Take says about the reach.json: nothing for an empty want, else an error that has it. The program is never run: the
// error of the run is there in every case, next to that of the table.
func takeErr(t *testing.T, root, lang, want string) {
	t.Helper()
	l := Lang{Name: lang, Obs: func(*Program, string, string) (prog.Obs, error) { return prog.Obs{}, errors.New("not run") }}
	_, err := Take(root, l, nil)
	switch {
	case err == nil || !strings.Contains(err.Error(), "not run"):
		t.Errorf("%s: the error of the run is lost: %v", lang, err)
	case want == "" && err.Error() != "program p: not run":
		t.Errorf("%s: %v", lang, err)
	case !strings.Contains(err.Error(), want):
		t.Errorf("%s: error %v, want %q in it", lang, err, want)
	}
}

func TestTakeUnusedCtxs(t *testing.T) {
	takeErr(t, writeTree(t, map[string]string{"go": reachJSON(`"call","ref"`, `"call","ref"`, true)}), "go", "")
	takeErr(t, writeTree(t, map[string]string{"go": reachJSON(`"call","ref"`, `"call"`, true)}), "go", `["ref"]`)
	// A control has no path: what it names uses nothing.
	takeErr(t, writeTree(t, map[string]string{"go": reachJSON(`"ref"`, `"ref"`, false)}), "go", `["ref"]`)
}

func TestTakeLayoutCtxs(t *testing.T) {
	for _, c := range []struct{ name, goNamed, named, want string }{
		{"the same", `"call","pkg"`, `"pkg"`, ""},
		{"neither", `"call"`, `"call"`, ""},
		{"file for pkg", `"pkg"`, `"file"`, `names ["file"] of ["file" "pkg"], but the Go program names ["pkg"]`},
		{"one more", `"pkg"`, `"file","pkg"`, `s--a--b: ctxs names ["file" "pkg"]`},
		{"missing", `"file"`, `"call"`, `names [] of`},
	} {
		for _, lang := range []string{"dart", "rust"} {
			t.Run(lang+" "+c.name, func(t *testing.T) {
				// Nothing is declared, so that checkDeclared has nothing to say.
				root := writeTree(t, map[string]string{"go": reachJSON("", c.goNamed, true), lang: reachJSON("", c.named, true)})
				takeErr(t, root, lang, c.want)
			})
		}
	}
	// Nothing to compare: the program is not in Go, or only one of the two reaches the row.
	takeErr(t, writeTree(t, map[string]string{"dart": reachJSON("", `"file"`, true)}), "dart", "")
	takeErr(t, writeTree(t, map[string]string{"go": reachJSON("", "", false), "rust": reachJSON("", `"file"`, true)}), "rust", "")
}

// The committed programs of every language pass the checks of their reach.json that need no run. The take of a language runs only when its own files change, and
// this test runs on any change of a template, also of the Go reach.json that the other languages are compared with.
func TestLoadCommittedPrograms(t *testing.T) {
	const root = "../../.."
	for _, lang := range []string{"go", "dart", "rust"} {
		dirs, err := filepath.Glob(filepath.Join(root, "templates", lang, "programs", "*", "reach.json"))
		if err != nil || len(dirs) == 0 {
			t.Fatalf("%s: no programs (%v)", lang, err)
		}
		for _, f := range dirs {
			p, err := Load(root, Lang{Name: lang}, filepath.Base(filepath.Dir(f)))
			if err == nil {
				err = p.checkReach()
			}
			if err != nil {
				t.Errorf("%s: %v", lang, err)
			}
		}
	}
}
