package axes

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yagihash/rivus-bench/harness/dirhash"
)

const repoRoot = "../.."

// The committed cache says what it holds: no go command checks the sources against .ziphash when there is no zip.
func TestGoModCacheAgrees(t *testing.T) {
	for _, d := range goDeps {
		t.Run(d.axis, func(t *testing.T) { checkCached(t, d) })
	}
}

func checkCached(t *testing.T, dep goDep) {
	dir := dep.dir(repoRoot)
	var names []string
	prefix := dep.module + "@" + dep.version + "/"
	if err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		names = append(names, prefix+filepath.ToSlash(rel))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	slices.Sort(names)
	want, err := dirhash.H1(names, func(n string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, strings.TrimPrefix(n, prefix))) })
	if err != nil {
		t.Fatal(err)
	}
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if got := read(dep.file(repoRoot, ".ziphash")); got != want {
		t.Errorf("%s holds %q, the sources hash to %q", dep.file(repoRoot, ".ziphash"), got, want)
	}
	if read(dep.file(repoRoot, ".mod")) != read(filepath.Join(dir, "go.mod")) {
		t.Error("the .mod file of the cache is not the go.mod of the sources")
	}
	if info := read(dep.file(repoRoot, ".info")); !strings.Contains(info, `"Version":"`+dep.version+`"`) {
		t.Errorf(".info is not of %s: %s", dep.version, info)
	}
}

// A fixture of the axis options builds with GOMODCACHE set to the committed cache, no network and an empty GOPATH, and reads the
// dependency from outside its own directory.
func TestOptionsFixtureUsesTheCommittedCache(t *testing.T) {
	options, _ := goDepOf("options")
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(abs, "axes", "go", "fixtures", "options--func-const")
	gopath := t.TempDir()
	goRun := func(args ...string) string {
		cmd := exec.Command("go", args...)
		cmd.Dir, cmd.Env = fixture, append(goModuleEnv(abs), "GOPATH="+gopath)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, stderr.String())
		}
		return string(out)
	}
	goRun("build", "-buildvcs=false", "-mod=readonly", "-o", os.DevNull, ".")
	goRun("list", "-m", "all")
	if deps := goRun("list", "-deps", "."); !strings.Contains(deps, options.module+"/funcopt\n") {
		t.Errorf("go list -deps does not have the dependency:\n%s", deps)
	}
	dir := strings.TrimSpace(goRun("list", "-m", "-f", "{{.Dir}}", options.module))
	if rel, err := filepath.Rel(fixture, dir); err != nil || !strings.HasPrefix(rel, "..") {
		t.Errorf("the dependency is in %q, not outside the fixture", dir)
	}
}
