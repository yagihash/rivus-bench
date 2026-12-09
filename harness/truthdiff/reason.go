package truthdiff

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/yagihash/rivus-bench/harness/combos"
)

// Reason classes.
const (
	NewSyntax       = "new-syntax"
	NewVariant      = "new-variant"
	NewProgram      = "new-program"
	TemplateFix     = "template-fix"
	MethodChange    = "method-change"
	ToolchainUpdate = "toolchain-update"
	Positions       = "positions"
	Unknown         = "unknown"
)

var classes = map[string]bool{NewSyntax: true, NewVariant: true, NewProgram: true, TemplateFix: true,
	MethodChange: true, ToolchainUpdate: true, Positions: true, Unknown: true}

// Commit is one commit as `git log` gives it.
type Commit struct {
	SHA, Subject, Body string
}

// GitLog is the git the reason rules need.
type GitLog interface {
	// Log returns the first-parent commits of old..new that touch any of the paths
	// (git pathspecs, globs allowed), newest first.
	Log(old, new string, paths ...string) ([]Commit, error)
	// PRCommits returns the full messages of the commits of the pull request merged by merge.
	PRCommits(merge string) ([]string, error)
}

// ToolchainReader reads the toolchain string of each language (`_meta.json`).
type ToolchainReader interface {
	Toolchains(Tree) (map[string]string, error)
}

// Override is one entry of release/reasons.json: a PR, or a row.
type Override struct {
	PR      int    `json:"pr,omitempty"`
	Kind    string `json:"kind,omitempty"`
	Lang    string `json:"lang,omitempty"`
	Fixture string `json:"fixture,omitempty"`
	ID      string `json:"id,omitempty"`
	Class   string `json:"class"`
}

// LoadReasons reads release/reasons.json.
func LoadReasons(path string) ([]Override, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var o []Override
	if err := json.Unmarshal(data, &o); err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	for _, e := range o {
		if !classes[e.Class] || (e.PR == 0 && e.Kind == "" && e.Lang == "" && e.Fixture == "" && e.ID == "") {
			return nil, fmt.Errorf("%s: bad entry %+v", path, e)
		}
	}
	return o, nil
}

// Context is what Classify reads besides the changes.
type Context struct {
	Old, New       Tree
	OldRef, NewRef string
	Toolchains     ToolchainReader // nil: the toolchain rule is off
	Git            GitLog          // nil: the PR rule is off
	Overrides      []Override
}

var (
	mergeRe  = regexp.MustCompile(`^Merge pull request #(\d+) `)
	prefixRe = regexp.MustCompile(`^(\w+)(\([^)]*\))?!?:`)
	trailer  = regexp.MustCompile(`(?m)^Truth-Reason:\s*(\S+)\s*$`)
)

// Classify sets Reason and PR of every change. The first rule that applies wins:
// structure, the PR, then release/reasons.json overrides everything.
// A change nothing applies to is Unknown; that is not an error.
func Classify(changes []Change, ctx Context) error {
	oldFix, err := fixturesOf(ctx.Old)
	if err != nil {
		return err
	}
	oldBase, err := comboBaseFixtures(ctx.Old)
	if err != nil {
		return err
	}
	changed := map[string]bool{}
	if ctx.Toolchains != nil {
		o, err := ctx.Toolchains.Toolchains(ctx.Old)
		if err != nil {
			return err
		}
		n, err := ctx.Toolchains.Toolchains(ctx.New)
		if err != nil {
			return err
		}
		for l, v := range n {
			if ov, ok := o[l]; ok && ov != v {
				changed[l] = true
			}
		}
	}
	// Two work trees have no commits to ask: the PR rule is off.
	useGit := ctx.Git != nil && !(ctx.OldRef == "WORKTREE" && ctx.NewRef == "WORKTREE")
	prs := map[string]prInfo{}
	for i := range changes {
		c := &changes[i]
		reason := structure(*c, oldFix, changed)
		if c.Class == Added && c.isXmodRow() && (oldBase[c.Lang+"/"+c.Fixture] || (c.Kind == "coverage" && oldFix[c.Lang+"/"+c.Fixture])) {
			reason = NewVariant
		}
		if useGit {
			ps := c.paths()
			p := strings.Join(ps, "\x00")
			info, ok := prs[p]
			if !ok {
				if info, err = lookupPR(ctx, ps); err != nil {
					return err
				}
				if fb := c.fallbackPaths(); len(info.prs) == 0 && fb != nil {
					if info, err = lookupPR(ctx, fb); err != nil {
						return err
					}
				}
				prs[p] = info
			}
			c.PR = info.pr
			c.PRs = info.prs
			if reason == "" {
				reason = info.class
			}
		}
		if reason == "" {
			reason = Unknown
		}
		for _, o := range ctx.Overrides {
			if o.matches(*c) {
				reason = o.Class
			}
		}
		c.Reason = reason
	}
	return nil
}

// paths are the files a change comes from, as git pathspecs (nil when unknown):
//   - a truth row: its truth file;
//   - a bodiless row: the Dart list of bodiless constructors;
//   - a coverage row: it is built from the table files of its syntax kind (templates/<lang>/rows,
//     meaning and the template) and from the truth it lists, so any of those, and the fixture
//     directory (but not the input hash of a Rust fixture, which follows the harness).
func (c Change) paths() []string {
	if c.Lang == "" || c.Fixture == "" {
		return nil
	}
	if k, ok := strings.CutPrefix(c.Kind, "std-"); ok {
		return []string{"stdlib/" + c.Lang + "/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if k, ok := strings.CutPrefix(c.Kind, "prog-"); ok {
		return []string{"programs/" + c.Lang + "/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if k, ok := strings.CutPrefix(c.Kind, "combo-async-"); ok {
		return []string{"combos/" + c.Lang + "/async/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if k, ok := strings.CutPrefix(c.Kind, "combo-xmod-"); ok {
		return []string{"combos/" + c.Lang + "/xmod/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if k, ok := strings.CutPrefix(c.Kind, "combo-ret-"); ok {
		return []string{"combos/" + c.Lang + "/return/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if k, ok := strings.CutPrefix(c.Kind, "combo-"); ok {
		return []string{"combos/" + c.Lang + "/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if c.Kind == "coverage" && c.Ctx != "" {
		if c.isXmodCell() {
			return []string{"combos/" + c.Lang + "/xmod/truth/" + c.Fixture + ".*"}
		}
		if c.isAsyncCell() {
			return []string{"combos/" + c.Lang + "/async/truth/" + c.Fixture + ".*"}
		}
		if c.isRetCell() {
			return []string{"combos/" + c.Lang + "/return/truth/" + c.Fixture + ".*"}
		}
		return []string{"combos/" + c.Lang + "/truth/" + c.Fixture + ".*"}
	}
	switch c.Kind {
	case "bodiless":
		return []string{"truth/" + c.Lang + "/_bodiless_ctors.json"}
	case "coverage":
		// The fixture id is the lower-cased syntax kind, plus "--<variant>".
		kind, _, _ := strings.Cut(c.Fixture, "--")
		t := ":(icase)templates/" + c.Lang + "/"
		return []string{"truth/" + c.Lang + "/" + c.Fixture + ".*", "fixtures/" + c.Lang + "/" + c.Fixture,
			t + "rows/" + kind + ".json", t + "meaning/" + kind + ".json", t + kind + ".tmpl",
			// The input hash of a Rust fixture changes whenever the harness does: it is not a change of the row.
			":(exclude)truth/" + c.Lang + "/" + c.Fixture + ".inputs"}
	}
	return []string{"truth/" + c.Lang + "/" + c.Fixture + "." + c.Kind + ".jsonl"}
}

// fallbackPaths are looked up only when paths() finds no commit. An n/a or todo cell has no truth
// file: its state is in the language's cell tables (which every cell of the language shares, so they
// must not mix into the truth lookup), and its fixture is a directory.
func (c Change) fallbackPaths() []string {
	if c.Kind != "coverage" || c.Ctx == "" || c.Lang == "" || c.Fixture == "" {
		return nil
	}
	if c.isXmodCell() { // G17: the xmod contexts are cells of the xmod tree; their n/a and todo are in the tree's own files
		return []string{"combos/" + c.Lang + "/xmod/fixtures/" + c.Fixture}
	}
	if c.isAsyncCell() { // G18: the async contexts are cells of the async tree, in both directions
		return []string{"combos/" + c.Lang + "/async/fixtures/" + c.Fixture}
	}
	if c.isRetCell() { // G14: the return direction has its own cell tables and fixtures
		return []string{"combos/" + c.Lang + "/return/fixtures/" + c.Fixture,
			"templates/" + c.Lang + "/combos/ret/na.json", "templates/" + c.Lang + "/combos/ret/todo.json"}
	}
	return []string{"combos/" + c.Lang + "/fixtures/" + c.Fixture,
		"templates/" + c.Lang + "/combos/na.json", "templates/" + c.Lang + "/combos/na-string.json", "templates/" + c.Lang + "/combos/todo.json"}
}

// progCoverage reports whether a change is a coverage row of a G15 program (id "<lang>-prog-<name>").
func progCoverage(c Change) bool {
	return c.Kind == "coverage" && strings.HasPrefix(c.Key, c.Lang+"-prog-")
}

// isRetCell reports whether a coverage change is a cell of the return direction (id "<lang>-<fixture>@<ctx>:ret").
func (c Change) isRetCell() bool {
	_, ret, ok := comboCoverage(c.Key)
	return ok && ret
}

// isXmodCell reports whether a coverage change is a cell of the xmod or xwork context (id "<lang>-<fixture>@xmod" or "@xwork").
func (c Change) isXmodCell() bool {
	ctx, _, ok := comboCoverage(c.Key)
	return ok && (ctx == "xmod" || ctx == "xwork")
}

// isAsyncCell reports whether a coverage change is a cell of an async context (G18): "<lang>-<fixture>@<ctx>" or "@<ctx>:ret".
func (c Change) isAsyncCell() bool {
	ctx, _, ok := comboCoverage(c.Key)
	return ok && combos.IsAsync(ctx)
}

// isXmodRow reports whether a change is a row or a cell of the xmod or xwork context (G17) or of an async context (G18): the contexts
// of the trees under combos/<lang>/ that add to fixtures that exist.
func (c Change) isXmodRow() bool {
	return strings.HasPrefix(c.Kind, "combo-xmod-") || strings.HasPrefix(c.Kind, "combo-async-") ||
		(c.Kind == "coverage" && (c.isXmodCell() || c.isAsyncCell()))
}

// comboBaseFixtures lists "lang/fixture" of the base fixtures of a tree (combos/<lang>/fixtures/<fixture>/...).
// G17, G18: xmod, xwork and the async contexts are new contexts for fixtures that exist (the same representatives as pkg), so an added
// row of those contexts whose base fixture exists in the old tree is a new-variant, not a new-program. A coverage
// cell counts too when the fixture has truth in the old tree: its pkg cell was n/a or todo, so it has no directory.
func comboBaseFixtures(t Tree) (map[string]bool, error) {
	files, err := t.Files("combos/")
	if err != nil {
		return nil, err
	}
	m := map[string]bool{}
	for _, f := range files {
		if p := strings.Split(f.Path, "/"); len(p) > 4 && p[2] == "fixtures" {
			m[p[1]+"/"+p[3]] = true
		}
	}
	return m, nil
}

func (o Override) matches(c Change) bool {
	switch {
	case o.PR != 0 && o.PR != c.PR:
		return false
	case o.Kind != "" && o.Kind != c.Kind, o.Lang != "" && o.Lang != c.Lang, o.Fixture != "" && o.Fixture != c.Fixture:
		return false
	case o.ID != "":
		return c.Key == o.ID || strings.HasSuffix(c.Key, "/"+o.ID)
	}
	return true
}

// fixturesOf lists "lang/fixture" of the truth files of a tree.
func fixturesOf(t Tree) (map[string]bool, error) {
	files, err := t.Files("truth/")
	if err != nil {
		return nil, err
	}
	m := map[string]bool{}
	for _, f := range files {
		p := strings.Split(f.Path, "/")
		if len(p) == 3 && strings.HasSuffix(p[2], ".jsonl") {
			name := p[2][:strings.Index(p[2], ".")]
			m[p[1]+"/"+name] = true
		}
	}
	std, err := t.Files("stdlib/")
	if err != nil {
		return nil, err
	}
	for _, f := range std {
		p := strings.Split(f.Path, "/")
		if len(p) == 4 && p[2] == "truth" && strings.HasSuffix(p[3], ".jsonl") {
			m["stdlib/"+p[1]+"/"] = true
			m["stdlib/"+p[1]+"/"+p[3][:strings.Index(p[3], ".")]] = true
		}
	}
	return m, nil
}

// structure is rule 1; "" when no structural class applies.
func structure(c Change, oldFix, toolchainChanged map[string]bool) string {
	_, hadDerived := c.Old["derived"]
	_, hasDerived := c.New["derived"]
	switch {
	case c.Class == Moved:
		return Positions
	case c.Class == Added && (strings.HasPrefix(c.Kind, "combo-") || c.Ctx != ""):
		return NewProgram // a combination of rows that exist is a new program, not a new syntax
	case c.Class == Added && (strings.HasPrefix(c.Kind, "std-") || stdCoverage(c)):
		return stdStructure(c, oldFix)
	case c.Class == Added && (strings.HasPrefix(c.Kind, "prog-") || progCoverage(c)):
		return NewProgram
	case c.Class == Added && strings.HasPrefix(c.Kind, "perf"):
		return NewProgram
	case c.Class == Added && !oldFix[c.Lang+"/"+c.Fixture]:
		return NewSyntax
	case c.Class == Added && c.Kind == "flow":
		return NewVariant
	case hasDerived && !hadDerived:
		return MethodChange
	case (c.Class == Verdict || c.Class == Fields) && toolchainChanged[c.Lang]:
		return ToolchainUpdate
	}
	return ""
}

type prInfo struct {
	pr    int
	class string
	prs   []PRRef
}

// lookupPR is rule 2: the newest commit of old..new that touched path.
func lookupPR(ctx Context, paths []string) (prInfo, error) {
	if len(paths) == 0 {
		return prInfo{}, nil
	}
	log, err := ctx.Git.Log(ctx.OldRef, ctx.NewRef, paths...)
	if err != nil || len(log) == 0 {
		return prInfo{}, err
	}
	var info prInfo
	for _, c := range log {
		n, title := prOf(c)
		info.prs = append(info.prs, PRRef{n, title})
	}
	c := log[0]
	title, msgs := c.Subject, []string{c.Body}
	if m := mergeRe.FindStringSubmatch(c.Subject); m != nil {
		info.pr, _ = strconv.Atoi(m[1])
		title = strings.TrimSpace(strings.SplitN(c.Body, "\n", 2)[0])
		if msgs, err = ctx.Git.PRCommits(c.SHA); err != nil {
			return info, err
		}
	}
	for _, msg := range msgs {
		if m := trailer.FindStringSubmatch(msg); m != nil && classes[m[1]] {
			info.class = m[1]
			return info, nil
		}
	}
	if m := prefixRe.FindStringSubmatch(title); m != nil {
		switch m[1] {
		case "fix":
			info.class = TemplateFix
		case "feat":
			info.class = MethodChange
		}
	}
	return info, nil
}

// prOf is the PR number (0 for a squash commit) and the title of a commit.
func prOf(c Commit) (int, string) {
	if m := mergeRe.FindStringSubmatch(c.Subject); m != nil {
		n, _ := strconv.Atoi(m[1])
		return n, strings.TrimSpace(strings.SplitN(c.Body, "\n", 2)[0])
	}
	return 0, c.Subject
}

// ExecGitLog runs git in Dir.
type ExecGitLog struct{ Dir string }

func (g ExecGitLog) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.Dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

func (g ExecGitLog) Log(old, new string, paths ...string) ([]Commit, error) {
	if old == "WORKTREE" {
		old = "HEAD"
	}
	if new == "WORKTREE" {
		new = "HEAD"
	}
	args := append([]string{"log", "--first-parent", "-z", "--format=%H%x00%s%x00%b", old + ".." + new, "--"}, paths...)
	out, err := g.run(args...)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(out) == "" {
		return nil, nil
	}
	f := strings.Split(strings.TrimRight(out, "\x00\n"), "\x00")
	var cs []Commit
	for i := 0; i+2 < len(f); i += 3 {
		cs = append(cs, Commit{strings.TrimSpace(f[i]), f[i+1], f[i+2]})
	}
	return cs, nil
}

func (g ExecGitLog) PRCommits(merge string) ([]string, error) {
	out, err := g.run("log", "-z", "--format=%B", merge+"^1.."+merge+"^2")
	if err != nil {
		return nil, err
	}
	return strings.Split(out, "\x00"), nil
}
