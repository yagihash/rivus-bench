package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

var (
	requireLine = regexp.MustCompile(`(?m)^(?:require\s+|\t)(\S+)\s+(v[^\s()]+)`)
	moduleLine  = regexp.MustCompile(`^# (\S+) (v\S+)$`)
)

// vendorFaults are the ways in which the go.mod, vendor/modules.txt and the directory vendor/ of a root disagree, each named. The modules
// of vendor/ are written here and kept by hand (docs/SPEC.md §11): no go command can write them again.
func vendorFaults(t *testing.T, root string) []string {
	t.Helper()
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var faults []string
	required := map[string]string{}
	for _, m := range requireLine.FindAllStringSubmatch(read("go.mod"), -1) {
		required[m[1]] = m[2]
	}
	listed, pkgs := map[string]string{}, map[string]bool{}
	explicit := map[string]bool{}
	mod := ""
	for _, l := range strings.Split(strings.TrimRight(read("vendor/modules.txt"), "\n"), "\n") {
		if m := moduleLine.FindStringSubmatch(l); m != nil {
			mod, listed[m[1]] = m[1], m[2]
		} else if strings.HasPrefix(l, "## explicit") {
			explicit[mod] = true
		} else if mod != "" && strings.HasPrefix(l, mod+"/") {
			pkgs[l] = true
		} else {
			faults = append(faults, "vendor/modules.txt: a line that is no module, marker or package of its module: "+l)
		}
	}
	for m, v := range required {
		if listed[m] != v || !explicit[m] {
			faults = append(faults, "go.mod requires "+m+" "+v+", vendor/modules.txt does not list it as explicit at that version")
		}
	}
	for m, v := range listed {
		if required[m] == "" {
			faults = append(faults, "vendor/modules.txt lists "+m+" "+v+", go.mod does not require it")
		}
	}
	found := map[string]bool{}
	err := filepath.WalkDir(filepath.Join(root, "vendor"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(filepath.Join(root, "vendor"), p)
		rel = filepath.ToSlash(rel)
		pkg := filepath.ToSlash(filepath.Dir(rel))
		switch {
		case rel == "modules.txt":
		case !strings.HasSuffix(rel, ".go"):
			faults = append(faults, "vendor/"+rel+": not a .go file")
		case !pkgs[pkg]:
			faults = append(faults, "vendor/"+rel+": vendor/modules.txt does not list its package "+pkg)
		default:
			found[pkg] = true
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for p := range pkgs {
		if !found[p] {
			faults = append(faults, "vendor/modules.txt lists the package "+p+", vendor/"+p+" has no .go file")
		}
	}
	sort.Strings(faults)
	return faults
}

// go.mod, vendor/modules.txt and vendor/ agree. Where go.mod and modules.txt disagree, the go command refuses to load any package
// ("inconsistent vendoring") and names the module before this test runs; a directory that does not match, it sees only when built.
func TestVendorAgrees(t *testing.T) {
	for _, f := range vendorFaults(t, root) {
		t.Error(f)
	}
}

func TestVendorFaultsAreNamed(t *testing.T) {
	const gomod = "module m\n\nrequire example.invalid/d v1.0.0\n"
	const txt = "# example.invalid/d v1.0.0\n## explicit; go 1.27\nexample.invalid/d/p\n"
	for _, c := range []struct{ name, gomod, txt, file, want string }{
		{"agree", gomod, txt, "example.invalid/d/p/p.go", ""},
		{"version", strings.Replace(gomod, "v1.0.0", "v1.0.1", 1), txt, "example.invalid/d/p/p.go", "does not list it as explicit at that version"},
		{"not required", "module m\n", txt, "example.invalid/d/p/p.go", "go.mod does not require it"},
		{"unlisted package", gomod, txt, "example.invalid/d/q/q.go", "does not list its package example.invalid/d/q"},
		{"missing package", gomod, txt, "example.invalid/d/p/README", "has no .go file"},
	} {
		dir := t.TempDir()
		for name, text := range map[string]string{"go.mod": c.gomod, "vendor/modules.txt": c.txt, "vendor/" + c.file: "package p\n"} {
			p := filepath.Join(dir, name)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		got := strings.Join(vendorFaults(t, dir), "\n")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
