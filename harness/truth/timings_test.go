package truth

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTimingsAggregateAndSort(t *testing.T) {
	tm := &Timings{}
	tm.add("b", 2*time.Second, 1*time.Second, 3, false)
	tm.add("a", 1*time.Second, 2*time.Second, 1, false) // ties with b on the total: by name
	tm.add("c", 10*time.Second, 500*time.Millisecond, 0, true)
	got := tm.Sorted()
	var ids []string
	for _, r := range got {
		ids = append(ids, r.Fixture)
	}
	if strings.Join(ids, ",") != "c,a,b" {
		t.Fatalf("order %v", ids)
	}
	s := tm.Summarize(30 * time.Second)
	if s.Fixtures != 3 || s.Variants != 4 || s.BuildS != 13 || s.RunS != 3.5 || s.TotalS != 16.5 || *s.DSYMDirs != 1 {
		t.Fatalf("summary %+v", s)
	}
	var b bytes.Buffer
	if err := WriteTimingsJSON(&b, got, s); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(b.String()), "\n")
	if len(lines) != 4 || !strings.HasPrefix(lines[0], `{"fixture":"c","build_s":10,"run_s":0.5,"total_s":10.5`) || !strings.Contains(lines[3], `"summary":true`) {
		t.Fatalf("json lines %q", lines)
	}
	if !strings.Contains(lines[3], `"dsym_found":1`) || strings.Contains(lines[3], "dsym_produced") {
		t.Fatalf("summary line %q", lines[3])
	}
	b.Reset()
	WriteTimingsTable(&b, got, s, 2)
	if n := strings.Count(b.String(), "\n"); n != 1+2+1+1 {
		t.Fatalf("table has %d lines:\n%s", n, b.String())
	}
}

func TestParseLinkArgs(t *testing.T) {
	lld := `env -u X LC_ALL="C" "cc" "-m64" "a.o" "-o" "a" "-fuse-ld=lld" "-B/x/gcc-ld"`
	if l, _ := parseLinkArgs(lld); l != "lld" {
		t.Errorf("got %q", l)
	}
	if l, _ := parseLinkArgs(`env "cc" "-m64" "-o" "a"`); !strings.HasPrefix(l, "ld ") {
		t.Errorf("got %q", l)
	}
	if l, _ := parseLinkArgs("nothing"); l != "unknown" {
		t.Errorf("got %q", l)
	}
	if d, s := cargoDebugSettings([]byte("[profile.dev]\ndebug = 1\nsplit-debuginfo = \"packed\"\n")); d != "1" || s != "packed" {
		t.Errorf("%q %q", d, s)
	}
}

func TestHasDSYMLooksInDeps(t *testing.T) {
	dir := t.TempDir()
	art := filepath.Join(dir, "bin")
	if hasDSYM(art) {
		t.Fatal("found a .dSYM in an empty directory")
	}
	if err := os.MkdirAll(filepath.Join(dir, "deps", "bin-abc.dSYM"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !hasDSYM(art) {
		t.Error("a .dSYM in deps/ was not found")
	}
}
