package truthdiff

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/yagihash/rivus-bench/harness/testtool"
)

// memTree reads each prefix list of its tree once, so tests that diff the
// whole work tree share one read of it.
type memTree struct {
	Tree
	mu    sync.Mutex
	files map[string][]File
}

func (m *memTree) Files(prefixes ...string) ([]File, error) {
	k := strings.Join(prefixes, "\x00")
	m.mu.Lock()
	defer m.mu.Unlock()
	if fs, ok := m.files[k]; ok {
		return fs, nil
	}
	fs, err := m.Tree.Files(prefixes...)
	if err != nil {
		return nil, err
	}
	if m.files == nil {
		m.files = map[string][]File{}
	}
	m.files[k] = fs
	return fs, nil
}

// worktree is the one read of the repository's work tree of this test binary.
var worktree = &memTree{Tree: DirTree{"../.."}}

// onlyLang reads one language of its tree: a prefix below truth/, perf/ or
// combos/ is narrowed to that language's directory.
type onlyLang struct {
	Tree
	lang string
}

func (o onlyLang) Files(prefixes ...string) ([]File, error) {
	if len(prefixes) == 0 {
		prefixes = []string{"truth/", "perf/", "combos/", "programs/"}
	}
	var ps []string
	for _, p := range prefixes {
		if top, rest, ok := strings.Cut(p, "/"); ok && rest == "" {
			p = top + "/" + o.lang + "/"
		}
		ps = append(ps, p)
	}
	return o.Tree.Files(ps...)
}

// commitTree makes a git repository of the files below dir, with one commit.
func commitTree(t *testing.T, dir string) {
	t.Helper()
	testtool.Need(t, "git")
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"commit", "-q", "-m", "x"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
}

// diffAllKinds diffs all kinds. The coverage kind reads only DirTree and
// GitTree, so it gets the wrapped trees; any warning is an error, as Diff
// would skip the kind without notice.
func diffAllKinds(o, n Tree) ([]Change, error) {
	raw := func(t Tree) Tree {
		if m, ok := t.(*memTree); ok {
			return m.Tree
		}
		return t
	}
	var rest []string
	for _, k := range Kinds() {
		if k != "coverage" {
			rest = append(rest, k)
		}
	}
	cs, ws, err := DiffW(o, n, rest)
	if err != nil {
		return nil, err
	}
	cc, ws2, err := DiffW(raw(o), raw(n), []string{"coverage"})
	if err != nil {
		return nil, err
	}
	if ws = append(ws, ws2...); len(ws) > 0 {
		return nil, fmt.Errorf("warnings: %+v", ws)
	}
	return append(cs, cc...), nil
}
