package ptake

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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

// loadErr checks the error of Load: none for an empty want, else one that has it.
func loadErr(t *testing.T, root, lang, want string) {
	t.Helper()
	_, err := Load(root, Lang{Name: lang}, "p")
	switch {
	case want == "" && err != nil:
		t.Errorf("%s: %v", lang, err)
	case want != "" && (err == nil || !strings.Contains(err.Error(), want)):
		t.Errorf("%s: error %v, want %q in it", lang, err, want)
	}
}

func TestLoadUnusedCtxs(t *testing.T) {
	loadErr(t, writeTree(t, map[string]string{"go": reachJSON(`"call","ref"`, `"call","ref"`, true)}), "go", "")
	loadErr(t, writeTree(t, map[string]string{"go": reachJSON(`"call","ref"`, `"call"`, true)}), "go", `["ref"]`)
	// A control has no path: what it names uses nothing.
	loadErr(t, writeTree(t, map[string]string{"go": reachJSON(`"ref"`, `"ref"`, false)}), "go", `["ref"]`)
}

func TestLoadLayoutCtxs(t *testing.T) {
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
				loadErr(t, root, lang, c.want)
			})
		}
	}
	// Nothing to compare: the program is not in Go, or only one of the two reaches the row.
	loadErr(t, writeTree(t, map[string]string{"dart": reachJSON("", `"file"`, true)}), "dart", "")
	loadErr(t, writeTree(t, map[string]string{"go": reachJSON("", "", false), "rust": reachJSON("", `"file"`, true)}), "rust", "")
}

// The committed programs of every language pass the checks of Load. The take of a language runs only when its own files change, and
// this test runs on any change of a template, also of the Go reach.json that the other languages are compared with.
func TestLoadCommittedPrograms(t *testing.T) {
	const root = "../../.."
	for _, lang := range []string{"go", "dart", "rust"} {
		dirs, err := filepath.Glob(filepath.Join(root, "templates", lang, "programs", "*", "reach.json"))
		if err != nil || len(dirs) == 0 {
			t.Fatalf("%s: no programs (%v)", lang, err)
		}
		for _, f := range dirs {
			if _, err := Load(root, Lang{Name: lang}, filepath.Base(filepath.Dir(f))); err != nil {
				t.Errorf("%s: %v", lang, err)
			}
		}
	}
}
