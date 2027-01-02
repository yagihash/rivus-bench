// Package truthdiff compares the truth of two versions of the repository.
// It uses the standard library only, and it does not import harness/truth.
//
// Grown coverage cells: a coverage change of an existing cell is new-variant by rule when only its
// rows count grew, or its carry set (values joined by "/") only gained values, with nothing removed
// and no verdict change (state, flow, string). A Truth-Reason trailer of the newest pull request that
// touched the cell's kind truth (stdlib/<lang>/truth/<kind>.*) replaces new-variant; a feat or fix
// title does not. A shrinking count, a lost carry value or any other field stays unknown unless
// the next rule or release/reasons.json names it.
//
// Coverage cells follow the rows of their fixture: when the pull request that touched the cell's own
// files names a class, that comes first; otherwise a coverage cell that changed takes the class of
// the pull request (its Truth-Reason trailer, else its title) that changed the rows of the same
// fixture in the same diff (calls, flow, cfg and the other kinds of the same tree: base, std, prog,
// or the combo tree of the cell; moved rows are not counted). It does not matter whether those rows
// were added, removed or changed, nor whether the cell's counts grew or shrank. When the rows were
// changed by several pull requests whose classes differ, or by a pull request that names no class,
// the cell is not decided by this rule: it is a grown cell (above), else unknown, because no single
// reason is true of it. This rule comes before the grown-cell rule, which is for a cell whose rows
// did not change.
//
// Pairing of moved combo rows: a calls row is paired by its exact key, then by rank within its shape
// (the fixture, the callee's name, the implicit flag and the via fields), and for the rows of
// combos/ the shape also carries the row's context and direction, which are what the row is, not
// where it is. A context added to a fixture therefore changes only the shapes of its own rows: the
// old contexts' rows keep their shapes and counts, and are moved, never removed plus added. A row
// whose context is gone is still removed; a shape (with its context) whose count changed stays
// ambiguous. A combo flow row is paired by its id, and the positions in it count as moved, not as
// fields: source, sink, each hop's call site (hop_sites) and the position in each hop's callee id
// (hop_callees); a hop's edge and the callee's name are compared as fields.
package truthdiff

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// File is one file of a tree; Path is slash-separated and relative to the root.
type File struct {
	Path string
	Data []byte
}

// Tree is the files of one version of the repository.
type Tree interface {
	// Files returns the files whose path starts with one of the prefixes
	// (all files when there is none), sorted by path.
	Files(prefixes ...string) ([]File, error)
}

func match(path string, prefixes []string) bool {
	if len(prefixes) == 0 {
		return true
	}
	for _, p := range prefixes {
		if strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// mayMatch reports whether a file below the directory dir (with its slash)
// can match the prefixes.
func mayMatch(dir string, prefixes []string) bool {
	if len(prefixes) == 0 {
		return true
	}
	for _, p := range prefixes {
		if strings.HasPrefix(dir, p) || strings.HasPrefix(p, dir) {
			return true
		}
	}
	return false
}

// treeTop are the top-level directories a tree reads.
var treeTop = map[string]bool{"truth": true, "perf": true, "combos": true, "programs": true, "stdlib": true, "axes": true, "codegen": true, "library": true}

// DirTree reads the files on disk below root (the ref WORKTREE; `truth` and `perf` only).
type DirTree struct{ Root string }

func (t DirTree) Files(prefixes ...string) ([]File, error) {
	var out []File
	err := filepath.WalkDir(t.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(t.Root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "." {
				return nil
			}
			// Only truth and perf, as GitTree; and no directory that no prefix can match.
			top, _, _ := strings.Cut(rel, "/")
			if (top == "programs" || top == "stdlib" || top == "library") && strings.Count(rel, "/") == 2 && !strings.HasSuffix(rel, "/truth") {
				return filepath.SkipDir // programs/<lang>/<name>, stdlib/<lang>/<kind> and library/<lang>/{fixtures,users,deps}: not truth
			}
			if (top == "axes" || top == "codegen") && strings.HasSuffix(rel, "/fixtures") {
				return filepath.SkipDir // axes/<lang>/fixtures and codegen/<lang>/fixtures: the fixtures are not truth
			}
			if !treeTop[top] || !mayMatch(rel+"/", prefixes) {
				return filepath.SkipDir
			}
			return nil
		}
		if top, _, _ := strings.Cut(rel, "/"); !treeTop[top] {
			return nil
		}
		if !match(rel, prefixes) {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out = append(out, File{rel, data})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, err
}

// GitTree reads the files of a git ref (`truth` and `perf` only).
type GitTree struct {
	Ref string
	Dir string // the repository; empty for the current directory
}

func (t GitTree) git(stdin io.Reader, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = t.Dir
	cmd.Stdin = stdin
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func (t GitTree) Files(prefixes ...string) ([]File, error) {
	list, err := t.git(nil, "ls-tree", "-r", "-z", "--full-tree", t.Ref, "--", "truth", "perf", "combos", "programs", "stdlib", "axes", "codegen", "library")
	if err != nil {
		return nil, err
	}
	var paths, objs []string
	for _, ent := range strings.Split(string(list), "\x00") {
		// "<mode> <type> <object>\t<path>"
		meta, path, ok := strings.Cut(ent, "\t")
		if !ok || !match(path, prefixes) {
			continue
		}
		f := strings.Fields(meta)
		if len(f) != 3 || f[1] != "blob" {
			continue
		}
		paths = append(paths, path)
		objs = append(objs, f[2])
	}
	if len(paths) == 0 {
		return nil, nil
	}
	raw, err := t.git(strings.NewReader(strings.Join(objs, "\n")+"\n"), "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	r := bufio.NewReader(bytes.NewReader(raw))
	out := make([]File, 0, len(paths))
	for _, p := range paths {
		hdr, err := r.ReadString('\n') // "<oid> blob <size>"
		if err != nil {
			return nil, fmt.Errorf("git cat-file: %v", err)
		}
		f := strings.Fields(hdr)
		if len(f) != 3 || f[1] != "blob" {
			return nil, fmt.Errorf("git cat-file: unexpected header %q", hdr)
		}
		n, err := strconv.Atoi(f[2])
		if err != nil {
			return nil, err
		}
		buf := make([]byte, n+1) // the content and its newline
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		out = append(out, File{p, buf[:n]})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

// TreeOf returns the tree of a ref: WORKTREE is the directory root.
func TreeOf(ref, root string) Tree {
	if ref == "WORKTREE" {
		return DirTree{root}
	}
	return GitTree{Ref: ref, Dir: root}
}
