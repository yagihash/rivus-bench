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
	"sort"
	"strings"

	"github.com/yagihash/rivus-bench/harness/table"
)

// The input hash of a Rust fixture (docs/DESIGN.md §6): a hash of everything that decides its truth, recorded in truth/rust: the shared one in
// _inputs.json, a fixture's in <id>.inputs. -skip-unchanged takes only the fixtures whose hash differs from the recorded one, and -verify-inputs
// checks the index against the files without building anything.

// InputsFile is the name of the index, in truth/<lang>.
const InputsFile = "_inputs.json"

// rustTakeGo lists, in one place, the Go files of the harness whose code takes the Rust truth: the packages that harness/truth
// imports (TestRustTakeGoFilesAreListed finds them), file by file. rustTakeGoNotUsed are the files of those packages that only the
// Go and the Dart take use, so a change in them does not move the Rust truth. A file in neither list fails the test: a new file
// must be put on one of them, and the hash of every fixture changes when it goes on the first.
var rustTakeGo = []string{
	"harness/gen/flow.go", "harness/gen/gen.go", "harness/gen/rust.go",
	"harness/rt/go/calls.go", "harness/rt/go/flow.go", "harness/rt/go/rt.go",
	"grammar/rust/lexical/lexical.go",
	"harness/table/arch.go", "harness/table/dir.go", "harness/table/experiment.go", "harness/table/experiment_check.go",
	"harness/table/lexical.go", "harness/table/meaning.go", "harness/table/operators.go", "harness/table/part.go", "harness/table/table.go",
	"harness/truth/canon.go", "harness/truth/columns.go", "harness/truth/flow.go", "harness/truth/flowcheck.go", "harness/truth/funcs.go", "harness/truth/inputs.go",
	"harness/truth/rust.go", "harness/truth/rustsdk.go", "harness/truth/take.go", "harness/truth/timings.go",
	"harness/wrap/rust.go", "harness/wrap/wrap.go",
}

var rustTakeGoNotUsed = []string{
	"harness/gen/dart.go", "harness/gen/stdlib.go", "harness/table/stdlib.go", "harness/table/stringreason.go",
	"harness/truth/combos.go", "harness/truth/dart.go", "harness/truth/dartstatic.go", "harness/truth/golang.go", "harness/truth/gostatic.go", "harness/truth/verify.go",
	"harness/wrap/dart.go", "harness/wrap/go.go",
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
		if m != nil {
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

// inputsSchema is the version of the index. Schema 1 had one hash per fixture that included the shared inputs; it is read as "everything
// stale". Schema 2 had every fixture's hash in the index ("fixtures"); schema 3 keeps only the shared hash there, and each fixture's hash
// is in truth/<lang>/<id>.inputs, so that two tasks on different fixtures never write the same file.
const inputsSchema = 3

// InputsExt is the suffix of a fixture's hash file, beside its .cfg.jsonl: one line, the sha256, and a newline.
const InputsExt = ".inputs"

// ReadInputs reads truth/<lang>/_inputs.json and the <id>.inputs files: the shared hash and fixture -> hash. A missing index is an empty
// one, and so is one of schema 1 (its fixture hashes include the shared inputs): everything is stale. Schema 2 is read as it was written
// (the hashes are in the index), so that the first take after this change converts it.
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
	case 1:
		return "", map[string]string{}, nil
	case 2:
		if v.Fixtures == nil {
			return "", map[string]string{}, nil
		}
		return v.Shared, v.Fixtures, nil
	case inputsSchema:
	default:
		return "", nil, fmt.Errorf("%s: unknown schema %d (this harness reads schema %d, and 2 and 1)", InputsFile, v.Schema, inputsSchema)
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
