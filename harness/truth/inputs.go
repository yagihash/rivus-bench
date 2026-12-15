package truth

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/table"
)

// The input hash of a Rust fixture: a hash of everything that decides its truth, recorded in truth/rust: the shared one in
// _inputs.json, a fixture's in <id>.inputs. -skip-unchanged takes only the fixtures whose hash differs from the recorded one, and -verify-inputs
// checks the index against the files without building anything. scripts/ci/lib.sh says how CI uses them.
//
// Two kinds of hash, both sha256. The shared hash is one for all fixtures: the Go files of the harness that take the truth (rustTakeGo),
// harness/rt/rust/Cargo.toml and src/ (the runtime, rt.rs), CARGO_PROFILE_DEV_OVERFLOW_CHECKS, and the output of `rustc -vV` without its `host:`
// line (the truth must be the same on the Mac that commits it and on the Linux that checks it, so the hash must be too). The fixture hash covers
// only the fixture's own inputs: every file of fixtures/rust/<id>/, the row of the table (as JSON) and, if the row has flow variants, its meaning
// table, and the RUSTFLAGS of the fixture. A change of a listed Go file, of the runtime or of the toolchain changes the shared hash and no fixture
// hash, so a pull request that changes the harness rewrites the index's one line and a pull request that adds or changes a fixture rewrites only
// that fixture's own hash file (two such pull requests do not conflict). -skip-unchanged and -verify-inputs read a changed shared hash as "every
// fixture changed" (the truth is taken again for all, which is the point) and a changed fixture hash as that fixture only.
//
// What the fixture hash covers beyond its own files (schema 4). The shared hash is the base: the Go files of rustTakeGo, the runtime, the
// toolchain and the build flags. Two groups of Go files are hashed into the fixture's hash instead, so that a change to them re-takes only the
// fixtures that read them: rustGroupCalls (the resolver, rustresolve.go: every fixture) and rustGroupFlow (the value-flow files: a fixture with a meaning
// table). The data the resolver reads by name, rustStdEntries (rustdata.go), enters the hash as the entries whose name the fixture source
// calls (`name(` or `name::<`, rustStdNamesIn), so adding an entry re-takes the fixtures that call it. A hash that misses an input would let
// -skip-unchanged keep a stale truth, so a miss must fail: rustStdGuard fails the take at a site that reads an entry the hash does not cover;
// TestRustInputsGroups changes each group file and checks that the hash moves; TestRustTakeGoFilesAreListed finds a Go file on no list;
// and the audit sample of the pull request job (take-truth -audit-inputs) takes again some of the fixtures that -skip-unchanged kept.
//
// Where it is recorded. The shared hash is in the committed index truth/rust/_inputs.json: {"schema":4,"shared":"<sha256>"}. Each fixture hash is
// in a file of its own beside the fixture's truth, truth/rust/<id>.inputs: one line, the sha256, and a newline. Before schema 3 every fixture's
// hash was in the index (schema 2, still read as it was), and an index of schema 1 (one hash per fixture that included the shared inputs) is read
// as empty: everything is stale. The hash is not a field of each cfg file's header line because that would put a value that only says "when"
// into the files that say "what"; the separate file shows in a diff as the fixtures that were taken again. It is written only by take-truth
// (never by hand): a full take rewrites them all (the file of a fixture that is gone is removed, like its truth files); a take with -only or
// -skip-unchanged updates the files of the fixtures it took and keeps the others, except that when the shared hash moved, the files of the
// fixtures it did not take are removed (their truth is stale, so -verify-inputs reports them as having no hash file). -verify-inputs also reports
// an <id>.inputs of a fixture that does not exist, like a stray truth file. A row of another machine (`arch`: its truth is taken only there and
// the other machine leaves its files as committed) keeps its recorded hash, so a change of it shows as a mismatch on its machine; it gets the
// current hash only when it has none.
//
// The flags. -only <globs> (any language) takes the fixtures whose directory name matches one of the comma-separated globs (path.Match); an error
// if none matches; the truth files of the others are left as they are. -skip-unchanged: a fixture whose current hash equals the recorded one and
// whose truth files exist is not built or run; its files stay as committed; the command says how many it took (on an unchanged tree 0; after a
// change to one fixture file 1; after a change to a listed Go file, the runtime, the toolchain or a build flag, all). -verify-inputs recomputes the
// hashes and fails when the index disagrees with the files (a fixture changed without its hash, a fixture without an entry, an entry of a fixture
// that is gone); it builds nothing and takes under a second; a row of another machine is compared only on its own machine; this is the check for a
// pull request. A change to a file of rustTakeGo needs the index regenerated with a full take, which a Mac does completely: the `arch` entries do
// not depend on it. A full take stays the check of determinism: -skip-unchanged trusts the recorded hash, so it is never the check that a hash is
// complete.
//
// Rows with `arch` in a pull request. The truth of those rows is taken only on linux/amd64, so a change to the shared inputs is checked there
// instead: scripts/ci/rust.sh compares the `shared` hash in truth/rust/_inputs.json with the one of the pull request's base (HEAD^1 of the merge
// commit that CI checks out; rust_shared_changed in scripts/ci/rust-mode.sh, tested by rust-mode_test.sh) and, when it differs, takes the truth of
// every `arch` row again (take-truth -lang rust -arch-only). If a truth file of them changes, the job fails, names the files and prints the patch in
// the log (check_clean, scripts/ci/apply-patch-from-log.sh); commit it. If none changes there is no second commit and the index stays as it is. If
// `shared` did not change, the only addition is the hand-edit check: a truth file of the pull request (against HEAD^1) whose fixture's hash file
// is the same as the base's fails the job, naming the fixtures (rust_hand_edited in scripts/ci/rust-mode.sh); a truth is a function of its inputs,
// so it was edited by hand or is stale, and -skip-unchanged would leave it. A change to an `arch` fixture itself (its files, its row, its meaning
// table) changes its own entry, which only a linux/amd64 take can renew: -verify-inputs then fails on linux/amd64 with `<id>: its inputs changed
// since the hash in truth/rust/_inputs.json was recorded (take its truth: take-truth -lang rust -only <id>)`, and the second commit is the result
// of that take-truth -only <ids> there (the patch of the log).

// InputsFile is the name of the index, in truth/<lang>.
const InputsFile = "_inputs.json"

// rustTakeGo lists, in one place, the Go files of the harness whose code takes the Rust truth: the packages that harness/truth
// imports (TestRustTakeGoFilesAreListed finds them), file by file. rustTakeGoNotUsed are the files of those packages that only the
// Go and the Dart take use, so a change in them does not move the Rust truth. A file in neither list fails the test: a new file
// must be put on one of them, and the hash of every fixture changes when it goes on the first.
var rustTakeGo = []string{
	"harness/gen/gen.go", "harness/gen/rust.go",
	"harness/rt/go/calls.go", "harness/rt/go/rt.go",
	"grammar/rust/lexical/lexical.go",
	"harness/table/arch.go", "harness/table/dir.go", "harness/table/experiment.go", "harness/table/experiment_check.go",
	"harness/table/lexical.go", "harness/table/operators.go", "harness/table/part.go", "harness/table/table.go",
	"harness/truth/canon.go", "harness/truth/columns.go", "harness/truth/funcs.go", "harness/truth/inputs.go",
	"harness/truth/rust.go", "harness/truth/rustsdk.go", "harness/truth/take.go", "harness/truth/timings.go",
	"harness/wrap/rust.go", "harness/wrap/wrap.go",
}

// rustGroupCalls and rustGroupFlow are Go files that only part of the takes read: the resolver (every fixture has calls), and the value-flow
// check (only a fixture with a meaning table has flow). Their hash is part of a fixture's hash, not of the shared one, so a change to
// the flow files re-takes the fixtures with flow only. rustTakeGoByName is the data that the resolver reads by name (rustStdEntries):
// a fixture's hash has the entries whose name its source calls (rustStdNamesIn), not the file.
var (
	rustGroupCalls   = []string{"harness/truth/rustresolve.go"}
	rustGroupFlow    = []string{"harness/gen/flow.go", "harness/rt/go/flow.go", "harness/table/meaning.go", "harness/truth/flow.go", "harness/truth/flowcheck.go"}
	rustTakeGoByName = []string{"harness/truth/rustdata.go"}
)

var rustTakeGoNotUsed = []string{
	"harness/gen/dart.go", "harness/gen/stdlib.go", "harness/table/stdlib.go", "harness/table/stringreason.go",
	"harness/truth/combos.go", "harness/truth/jobs.go", "harness/truth/stdlib.go", "harness/truth/dart.go", "harness/truth/doc.go", "harness/truth/dartstatic.go", "harness/truth/golang.go", "harness/truth/gostatic.go", "harness/truth/verify.go",
	"harness/wrap/dart.go", "harness/wrap/go.go", "harness/wrap/expr.go", "harness/wrap/expr_dart.go", "harness/wrap/expr_rust.go",
}

// rustRuntimeDirs are the files of the Rust runtime that every fixture is built with (the driver, rt.rs): the Cargo.toml and src/ of the crate.
var rustRuntimeDirs = []string{"harness/rt/rust/Cargo.toml", "harness/rt/rust/src"}

// RustInputs returns the shared hash and the function that hashes the inputs of one Rust fixture, for the tree at root. The shared hash
// covers what every fixture has in common and is recorded once (under "shared" in the index); a fixture's hash covers only its own
// inputs, so a harness change moves the shared hash and no fixture hash. What the shared hash reads: the Go files
// above, the runtime, `rustc -vV` (the toolchain, without its `host:` line: the truth is the same on the machines that take it),
// the build flags that do not depend on the fixture (CARGO_PROFILE_DEV_OVERFLOW_CHECKS). What a fixture's hash reads: every file of
// fixtures/rust/<id>, the row (as JSON), the meaning table of the row if it has one, and the RUSTFLAGS of the fixture.
func RustInputs(root string) (string, func(id string, row table.Row, m *table.Meaning) (string, error), error) {
	part := func(h hash.Hash, name string, b []byte) {
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], uint64(len(name)))
		h.Write(n[:])
		h.Write([]byte(name))
		binary.BigEndian.PutUint64(n[:], uint64(len(b)))
		h.Write(n[:])
		h.Write(b)
	}
	h := sha256.New()
	files := append([]string{}, rustTakeGo...)
	for _, d := range rustRuntimeDirs {
		err := filepath.WalkDir(filepath.Join(root, d), func(p string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() {
				rel, _ := filepath.Rel(root, p)
				files = append(files, filepath.ToSlash(rel))
			}
			return err
		})
		if err != nil {
			return "", nil, err
		}
	}
	sort.Strings(files)
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			return "", nil, err
		}
		part(h, f, b)
	}
	cmd := exec.Command("rustc", "-vV")
	cmd.Dir = root // the toolchain the builds use (rustBuild)
	out, err := cmd.Output()
	if err != nil {
		return "", nil, fmt.Errorf("rustc -vV: %w", err)
	}
	var vv []string
	for _, l := range strings.Split(string(out), "\n") {
		if !strings.HasPrefix(l, "host:") {
			vv = append(vv, l)
		}
	}
	part(h, "rustc", []byte(strings.Join(vv, "\n")))
	part(h, "CARGO_PROFILE_DEV_OVERFLOW_CHECKS", []byte(os.Getenv("CARGO_PROFILE_DEV_OVERFLOW_CHECKS")))
	shared := hex.EncodeToString(h.Sum(nil))
	group := func(files []string) ([]byte, error) { // the files of a group, hashed as one
		gh := sha256.New()
		for _, f := range files {
			b, err := os.ReadFile(filepath.Join(root, f))
			if err != nil {
				return nil, err
			}
			part(gh, f, b)
		}
		return gh.Sum(nil), nil
	}
	calls, err := group(rustGroupCalls)
	if err != nil {
		return "", nil, err
	}
	flow, err := group(rustGroupFlow)
	if err != nil {
		return "", nil, err
	}
	return shared, func(id string, row table.Row, m *table.Meaning) (string, error) {
		h := sha256.New() // one per call: the take hashes its fixtures in parallel
		part(h, "id", []byte(id))
		src := filepath.Join(root, "fixtures", "rust", id)
		var names []string
		err := filepath.WalkDir(src, func(p string, e fs.DirEntry, err error) error {
			if err == nil && !e.IsDir() {
				rel, _ := filepath.Rel(src, p)
				names = append(names, filepath.ToSlash(rel))
			}
			return err
		})
		if err != nil {
			return "", err
		}
		sort.Strings(names)
		for _, n := range names {
			b, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(n)))
			if err != nil {
				return "", err
			}
			part(h, "file "+n, b)
		}
		rb, err := json.Marshal(row)
		if err != nil {
			return "", err
		}
		part(h, "row", rb)
		part(h, "group calls", calls)
		var all []byte
		for _, n := range names {
			b, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(n)))
			if err != nil {
				return "", err
			}
			all = append(all, b...)
			all = append(all, '\n') // a name does not run across the end of one file into the next
		}
		for _, n := range rustStdNamesIn(string(all)) {
			part(h, "std "+n, []byte(rustStdEntries[n]))
		}
		if m != nil {
			part(h, "group flow", flow)
			mb, err := json.Marshal(m)
			if err != nil {
				return "", err
			}
			part(h, "meaning", mb)
		}
		part(h, "rustflags", []byte(rustFlags(id)))
		return hex.EncodeToString(h.Sum(nil)), nil
	}, nil
}

// rustStdNamesIn is the sorted names of rustStdEntries that the source calls, written `name(` or `name::<` (white space allowed before them):
// the entries that are in the hash of a fixture. The resolver fails when it uses an entry whose name is not here (rustStdGuard).
func rustStdNamesIn(src string) []string {
	var out []string
	for n := range rustStdEntries {
		if regexp.MustCompile(`\b` + n + `\s*(?:\(|::<)`).MatchString(src) {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// inputsSchema is the version of the index. Schema 1 had one hash per fixture that included the shared inputs; it is read as "everything
// stale". Schema 2 had every fixture's hash in the index ("fixtures"); schema 3 keeps only the shared hash there (schema 4 changes what a fixture's hash covers: the calls group, the flow group, the std entries by name; it is read as empty), and each fixture's hash
// is in truth/<lang>/<id>.inputs, so that two tasks on different fixtures never write the same file.
const inputsSchema = 4

// InputsExt is the suffix of a fixture's hash file, beside its .cfg.jsonl: one line, the sha256, and a newline.
const InputsExt = ".inputs"

// ReadInputs reads truth/<lang>/_inputs.json and the <id>.inputs files: the shared hash and fixture -> hash. A missing index is an empty
// one, and so is one of schema 1 (its fixture hashes include the shared inputs): everything is stale. Schema 2 is read as it was written
// (the hashes are in the index), so that the first take after this change converts it. Schema 3 is read as empty too (its hashes cover less).
func ReadInputs(root, lang string) (string, map[string]string, error) {
	b, err := os.ReadFile(filepath.Join(root, "truth", lang, InputsFile))
	if os.IsNotExist(err) {
		return "", map[string]string{}, nil
	}
	if err != nil {
		return "", nil, err
	}
	var v struct {
		Schema   int               `json:"schema"`
		Shared   string            `json:"shared"`
		Fixtures map[string]string `json:"fixtures"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return "", nil, fmt.Errorf("%s: %w", InputsFile, err)
	}
	switch v.Schema {
	case 1, 3:
		return "", map[string]string{}, nil
	case 2:
		if v.Fixtures == nil {
			return "", map[string]string{}, nil
		}
		return v.Shared, v.Fixtures, nil
	case inputsSchema:
	default:
		return "", nil, fmt.Errorf("%s: unknown schema %d (this harness reads schema %d and 2; 1 and 3 are read as empty)", InputsFile, v.Schema, inputsSchema)
	}
	ents, err := os.ReadDir(filepath.Join(root, "truth", lang))
	if err != nil {
		return "", nil, err
	}
	idx := map[string]string{}
	for _, e := range ents {
		if id, ok := strings.CutSuffix(e.Name(), InputsExt); ok && !strings.HasPrefix(id, "_") {
			h, err := os.ReadFile(filepath.Join(root, "truth", lang, e.Name()))
			if err != nil {
				return "", nil, err
			}
			idx[id] = strings.TrimSpace(string(h))
		}
	}
	return v.Shared, idx, nil
}

// inputsJSON is the content of the index: the shared hash only (the fixtures' hashes are in their own files).
func inputsJSON(shared string) ([]byte, error) {
	b, err := json.Marshal(map[string]any{"schema": inputsSchema, "shared": shared})
	return append(b, '\n'), err
}

// truthExists says whether the truth files that a take of the fixture writes are all there.
func truthExists(root, lang, id string, hasFlow bool) bool {
	exts := []string{".cfg.jsonl", ".calls.jsonl"}
	if hasFlow {
		exts = append(exts, ".flow.jsonl")
	}
	for _, e := range exts {
		if _, err := os.Stat(filepath.Join(root, "truth", lang, id+e)); err != nil {
			return false
		}
	}
	return true
}
