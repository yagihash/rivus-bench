package truth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// Timings collects, per fixture, the time of one take spent on the build (compile and link) and on the run (every pass of the
// driver: the decision sequences, the flow variants with each source value). It is the tool of docs/goals.md §3 condition 7.1:
// it measures, it changes nothing in the truth. The times are wall-clock seconds of that fixture's own steps, taken while the
// other fixtures run beside it (the take runs one worker per CPU), so they include the waiting for a busy machine; the sum of
// all fixtures is more than the wall-clock time of the take.
type Timings struct {
	mu   sync.Mutex
	recs []FixtureTiming
	dsym int // fixtures whose target directory has a .dSYM
}

// FixtureTiming is one line of the timings file.
type FixtureTiming struct {
	Fixture  string  `json:"fixture"`
	BuildS   float64 `json:"build_s"`
	RunS     float64 `json:"run_s"`
	TotalS   float64 `json:"total_s"`
	Variants int     `json:"variants"`
}

// Summary is the last line of the timings file.
type Summary struct {
	Summary      bool    `json:"summary"`
	Host         string  `json:"host"`
	Rustc        string  `json:"rustc,omitempty"`
	Fixtures     int     `json:"fixtures"`
	Variants     int     `json:"variants"`
	BuildS       float64 `json:"build_s"`
	RunS         float64 `json:"run_s"`
	TotalS       float64 `json:"total_s"`
	WallS        float64 `json:"wall_s"`
	Debuginfo    string  `json:"debuginfo,omitempty"`
	SplitDebug   string  `json:"split_debuginfo,omitempty"`
	DSYMDirs     *int    `json:"dsym_produced,omitempty"`
	Dsymutil     string  `json:"dsymutil,omitempty"`
	Linker       string  `json:"linker,omitempty"`
	LinkerSource string  `json:"linker_source,omitempty"`
}

func secs(d time.Duration) float64 { return math.Round(d.Seconds()*1000) / 1000 }

func (t *Timings) add(id string, build, run time.Duration, variants int, dsym bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.recs = append(t.recs, FixtureTiming{Fixture: id, BuildS: secs(build), RunS: secs(run), TotalS: secs(build + run), Variants: variants})
	if dsym {
		t.dsym++
	}
}

// Sorted returns the fixtures, slowest (build plus run) first; equal times in the order of the names.
func (t *Timings) Sorted() []FixtureTiming {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := append([]FixtureTiming(nil), t.recs...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].TotalS != out[j].TotalS {
			return out[i].TotalS > out[j].TotalS
		}
		return out[i].Fixture < out[j].Fixture
	})
	return out
}

// Summarize totals the fixtures; the environment fields are filled by the caller (TimingsEnv). wall is the time of the take.
func (t *Timings) Summarize(wall time.Duration) Summary {
	s := Summary{Summary: true, Host: runtime.GOOS + "/" + runtime.GOARCH, WallS: secs(wall)}
	for _, r := range t.Sorted() {
		s.Fixtures++
		s.Variants += r.Variants
		s.BuildS += r.BuildS
		s.RunS += r.RunS
	}
	s.BuildS, s.RunS = math.Round(s.BuildS*1000)/1000, math.Round(s.RunS*1000)/1000
	s.TotalS = math.Round((s.BuildS+s.RunS)*1000) / 1000
	d := t.dsym
	s.DSYMDirs = &d
	return s
}

// WriteJSON writes one JSON line per fixture, slowest first, and the summary as the last line.
func WriteTimingsJSON(w io.Writer, recs []FixtureTiming, s Summary) error {
	enc := json.NewEncoder(w)
	for _, r := range recs {
		if err := enc.Encode(r); err != nil {
			return err
		}
	}
	return enc.Encode(s)
}

// WriteTimingsTable prints the n slowest fixtures (recs is sorted) and the totals as a table.
func WriteTimingsTable(w io.Writer, recs []FixtureTiming, s Summary, n int) {
	if n > len(recs) {
		n = len(recs)
	}
	fmt.Fprintf(w, "%9s %9s %9s %5s  %s\n", "build_s", "run_s", "total_s", "vars", "fixture")
	for _, r := range recs[:n] {
		fmt.Fprintf(w, "%9.2f %9.2f %9.2f %5d  %s\n", r.BuildS, r.RunS, r.TotalS, r.Variants, r.Fixture)
	}
	fmt.Fprintf(w, "%9.2f %9.2f %9.2f %5d  total of %d fixtures (the take took %.1f s)\n", s.BuildS, s.RunS, s.TotalS, s.Variants, s.Fixtures, s.WallS)
	found := "unknown"
	if s.DSYMDirs != nil {
		found = fmt.Sprint(*s.DSYMDirs)
	}
	fmt.Fprintf(w, "host %s; rustc %s; debuginfo %s, split-debuginfo %s; dsymutil: %s, .dSYM found: %s; linker: %s (%s)\n",
		s.Host, s.Rustc, s.Debuginfo, s.SplitDebug, s.Dsymutil, found, s.Linker, s.LinkerSource)
}

// TimingsEnv fills the environment fields of the summary for the Rust take: the rustc version, the debuginfo setting of the
// fixtures' dev profile and what the linker is. It does not fail: a probe that does not work leaves its field saying so.
func TimingsEnv(root string, s *Summary) {
	cmd := exec.Command("rustc", "--version")
	cmd.Dir = root
	if b, err := cmd.Output(); err == nil {
		s.Rustc = strings.TrimSpace(string(b))
	} else {
		s.Rustc = "unknown: " + err.Error()
	}
	s.Debuginfo, s.SplitDebug = "unknown", "unknown"
	if ms, _ := filepath.Glob(filepath.Join(root, "fixtures", "rust", "*", "Cargo.toml")); len(ms) > 0 {
		if b, err := os.ReadFile(ms[0]); err == nil {
			s.Debuginfo, s.SplitDebug = cargoDebugSettings(b)
		}
	}
	if runtime.GOOS == "darwin" {
		// rustc runs dsymutil only for split-debuginfo=packed; "unspecified" is cargo's default for the dev profile on macOS (unpacked).
		// what the setting expects; the .dSYM directories that the take found are DSYMDirs, reported next to it
		if s.SplitDebug == "packed" {
			s.Dsymutil = "expected"
		} else {
			s.Dsymutil = "not expected"
		}
	} else {
		s.Dsymutil = "n/a (not macOS)"
	}
	s.Linker, s.LinkerSource = rustLinker(root)
}

var (
	cargoDebugRe = regexp.MustCompile(`(?m)^debug\s*=\s*"?([\w]+)"?`)
	cargoSplitRe = regexp.MustCompile(`(?m)^split-debuginfo\s*=\s*"?([\w]+)"?`)
)

// cargoDebugSettings reads `debug` and `split-debuginfo` from a fixture's Cargo.toml (its [profile.dev] has only these).
func cargoDebugSettings(toml []byte) (debug, split string) {
	debug, split = "default", "default"
	if m := cargoDebugRe.FindSubmatch(toml); m != nil {
		debug = string(m[1])
	}
	if m := cargoSplitRe.FindSubmatch(toml); m != nil {
		split = string(m[1])
	}
	return debug, split
}

// rustLinker asks rustc for the command that links an empty program (`--print link-args`, which stable rustc takes only with
// RUSTC_BOOTSTRAP=1) and reads the linker out of it.
func rustLinker(root string) (linker, source string) {
	tmp, err := os.MkdirTemp("", "timings-link-")
	if err != nil {
		return "unknown", err.Error()
	}
	defer os.RemoveAll(tmp)
	src := filepath.Join(tmp, "a.rs")
	if err := os.WriteFile(src, []byte("fn main() {}\n"), 0o644); err != nil {
		return "unknown", err.Error()
	}
	env := os.Environ()
	if abs, err := filepath.Abs(filepath.Join(root, "harness")); err == nil {
		if le, err := rustLinkEnv(filepath.Dir(abs)); err == nil {
			env = append(env, le...)
		}
	}
	cmd := exec.Command("rustc", "--print", "link-args", "--out-dir", tmp, src)
	cmd.Dir = root
	cmd.Env = append(env, "RUSTC_BOOTSTRAP=1")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "unknown", "rustc --print link-args failed: " + err.Error()
	}
	return parseLinkArgs(out.String())
}

var quotedRe = regexp.MustCompile(`(?:^|\s)"([^"]*)"`)

// parseLinkArgs finds the linker in the text of `rustc --print link-args`: the program is the first quoted word after the
// environment setup (`env ... "cc" "-m64" ...`), and -fuse-ld=... or the gcc-ld directory of the self-contained lld says which ld it uses.
func parseLinkArgs(text string) (linker, source string) {
	var words []string
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, `"-o"`) {
			for _, m := range quotedRe.FindAllStringSubmatch(line, -1) {
				words = append(words, m[1])
			}
			break
		}
	}
	if len(words) == 0 {
		return "unknown", "no link command in the output of rustc --print link-args"
	}
	prog := words[0]
	for _, w := range words {
		if strings.HasPrefix(w, "-fuse-ld=") {
			return strings.TrimPrefix(w, "-fuse-ld="), "-fuse-ld in the link command of rustc (program " + prog + ")"
		}
	}
	for _, w := range words {
		if strings.Contains(w, "gcc-ld") || strings.Contains(w, "rust-lld") {
			return "lld", "rust-lld in the link command of rustc (program " + prog + ")"
		}
	}
	return "ld (default of " + prog + ")", "no -fuse-ld in the link command of rustc (program " + prog + ")"
}

// hasDSYM reports whether the directory of a built binary, or its deps/ (where cargo puts the copy it links), holds a .dSYM.
func hasDSYM(art string) bool {
	dir := filepath.Dir(art)
	for _, d := range []string{dir, filepath.Join(dir, "deps")} {
		ents, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if strings.HasSuffix(e.Name(), ".dSYM") {
				return true
			}
		}
	}
	return false
}

// timingVariants counts the value-flow variants of the wrapped Rust fixture (flow_* and ctrl_1, the ones rustFlowMain gives the driver).
func timingVariants(l Lang, wrapped []byte) int {
	if l.Name != "rust" {
		return 0
	}
	return len(rustVariantRe.FindAll(wrapped, -1))
}
