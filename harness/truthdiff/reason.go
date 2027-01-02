package truthdiff

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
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
	// PRTitle is the title of the pull request being checked. It names the PR of a synthetic merge commit
	// (GitHub's refs/pull/N/merge, "Merge <head> into <base>"), which has no title of its own.
	PRTitle string
}

var (
	mergeRe = regexp.MustCompile(`^Merge pull request #(\d+) `)
	// syntheticRe is the subject of the merge commit GitHub makes for a pull request's merge ref.
	syntheticRe = regexp.MustCompile(`^Merge [0-9a-f]{40} into [0-9a-f]{40}$`)
	prefixRe    = regexp.MustCompile(`^(\w+)(\([^)]*\))?!?:`)
	trailer     = regexp.MustCompile(`(?m)^Truth-Reason:\s*(\S+)\s*$`)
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
	var deferred []int
	prClass := make([]string, len(changes)) // the class of the PR of each change (its trailer or title), whatever the structure says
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
			prClass[i] = info.class
			if reason == "" {
				reason = info.class
			}
		}
		if reason == "" && c.Kind == "coverage" && (c.Class == Fields || c.Class == Verdict) {
			deferred = append(deferred, i) // the reason of the fixture's rows decides it, below
			continue
		}
		r, err := settle(ctx, c, reason, useGit, prs)
		if err != nil {
			return err
		}
		c.Reason = r
	}
	if len(deferred) == 0 {
		return nil
	}
	rows := map[string]*rowReasons{}
	for i := range changes {
		c := changes[i]
		if c.Kind == "coverage" || c.Reason == Positions {
			continue // a moved row does not change a count
		}
		k := c.treeKey()
		if rows[k] == nil {
			rows[k] = &rowReasons{}
		}
		rows[k].add(c, prClass[i])
	}
	for _, i := range deferred {
		c := &changes[i]
		reason := ""
		if r := rows[c.treeKey()]; r != nil && len(r.classes) == 1 { // "" when that PR names no class
			reason = r.classes[0]
			if c.PR == 0 {
				c.PR = r.pr
			}
		}
		r, err := settle(ctx, c, reason, useGit, prs)
		if err != nil {
			return err
		}
		c.Reason = r
	}
	return nil
}

// paths are the files a change comes from, as git pathspecs (nil when unknown):
//   - a truth row: its truth file;
//   - a row of a scale program (perf-meta, perf-flow): its meta.json or flow.jsonl;
//   - an added or removed scale program (perf): its directory;
//   - a bodiless row: the Dart list of bodiless constructors;
//   - a coverage row: it is built from the table files of its syntax kind (templates/<lang>/rows,
//     meaning and the template) and from the truth it lists, so any of those, and the fixture
//     directory (but not the input hash of a Rust fixture, which follows the harness);
//   - the coverage row of a program ("prog-<name>"): its program.json and its truth files.
func (c Change) paths() []string {
	if c.Lang == "" || c.Fixture == "" {
		return nil
	}
	if k, ok := strings.CutPrefix(c.Kind, "std-"); ok {
		return []string{"stdlib/" + c.Lang + "/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if k, ok := strings.CutPrefix(c.Kind, "axis-"); ok {
		return []string{"axes/" + c.Lang + "/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if axisCoverage(c) {
		return []string{"axes/" + c.Lang + "/truth/" + c.Fixture + ".*"}
	}
	if k, ok := strings.CutPrefix(c.Kind, "codegen-"); ok {
		return []string{"codegen/" + c.Lang + "/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if codegenCoverage(c) {
		return []string{"codegen/" + c.Lang + "/truth/" + c.Fixture + ".*"}
	}
	if k, ok := strings.CutPrefix(c.Kind, "library-"); ok {
		return []string{"library/" + c.Lang + "/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if libraryCoverage(c) {
		return []string{"library/" + c.Lang + "/truth/" + c.Fixture + ".*"}
	}
	if k, ok := strings.CutPrefix(c.Kind, "prog-"); ok {
		return []string{"programs/" + c.Lang + "/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if progCoverage(c) {
		name := strings.TrimPrefix(c.Fixture, "prog-")
		return []string{"programs/" + c.Lang + "/" + name + "/program.json", "programs/" + c.Lang + "/truth/" + name + ".*"}
	}
	if k, ok := strings.CutPrefix(c.Kind, "combo-async-"); ok {
		return []string{"combos/" + c.Lang + "/async/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if k, ok := strings.CutPrefix(c.Kind, "combo-dyn-"); ok {
		return []string{"combos/" + c.Lang + "/dyn/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if k, ok := strings.CutPrefix(c.Kind, "combo-nest-"); ok {
		return []string{"combos/" + c.Lang + "/nest/truth/" + c.Fixture + "." + k + ".jsonl"}
	}
	if k, ok := strings.CutPrefix(c.Kind, "combo-try-"); ok {
		return []string{"combos/" + c.Lang + "/try/truth/" + c.Fixture + "." + k + ".jsonl"}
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
		if c.isDynCell() {
			return []string{"combos/" + c.Lang + "/dyn/truth/" + c.Fixture + ".*"}
		}
		if c.isNestCell() {
			return []string{"combos/" + c.Lang + "/nest/truth/" + c.Fixture + ".*"}
		}
		if c.isTryCell() {
			return []string{"combos/" + c.Lang + "/try/truth/" + c.Fixture + ".*"}
		}
		if c.isRetCell() {
			return []string{"combos/" + c.Lang + "/return/truth/" + c.Fixture + ".*"}
		}
		return []string{"combos/" + c.Lang + "/truth/" + c.Fixture + ".*"}
	}
	switch c.Kind {
	case "perf": // an added or removed scale program: its whole directory
		return []string{"perf/" + c.Lang + "/" + c.Fixture}
	case "perf-meta": // Fixture is "<shape>/<size>"
		return []string{"perf/" + c.Lang + "/" + c.Fixture + "/meta.json"}
	case "perf-flow":
		return []string{"perf/" + c.Lang + "/" + c.Fixture + "/flow.jsonl"}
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
// must not mix into the truth lookup), and its fixture is a directory. A program's n/a, todo or not_built
// row gets its state from its language's na.json and template directory. The row exists as long as any
// language has that template, so an added or removed row looks at every language's.
func (c Change) fallbackPaths() []string {
	if codegenCoverage(c) { // the same for a cell of the codegen set
		return []string{"codegen/" + c.Lang + "/fixtures/" + c.Fixture, "templates/" + c.Lang + "/codegen/" + strings.SplitN(c.Fixture, "--", 2)[0] + ".json"}
	}
	if libraryCoverage(c) { // the same for a cell of the library set
		return []string{"library/" + c.Lang + "/fixtures/" + c.Fixture, "templates/" + c.Lang + "/library/" + strings.SplitN(c.Fixture, "--", 2)[0] + ".json"}
	}
	if axisCoverage(c) { // a todo or n/a cell has no truth file: its state is in the table and the fixture directory
		return []string{"axes/" + c.Lang + "/fixtures/" + c.Fixture, "templates/" + c.Lang + "/axes/" + strings.SplitN(c.Fixture, "--", 2)[0] + ".json"}
	}
	if progCoverage(c) {
		lang := c.Lang
		if c.Class == Added || c.Class == Removed {
			lang = "*"
		}
		// The trailing "/*" is needed: a pathspec with a "*" does not match a directory's files by its name alone.
		return []string{"templates/" + c.Lang + "/programs/na.json", "templates/" + lang + "/programs/" + strings.TrimPrefix(c.Fixture, "prog-") + "/*"}
	}
	if c.Kind != "coverage" || c.Ctx == "" || c.Lang == "" || c.Fixture == "" {
		return nil
	}
	for _, t := range []struct {
		tree string
		is   bool
	}{{"xmod", c.isXmodCell()}, {"async", c.isAsyncCell()}, {"dyn", c.isDynCell()}, {"nest", c.isNestCell()}, {"try", c.isTryCell()}} { // G17, G18, G22, G23: the contexts are cells of the tree
		if t.is {
			return c.treeFallbackPaths(t.tree)
		}
	}
	if c.isRetCell() { // G14: the return direction has its own cell tables and fixtures
		return []string{"combos/" + c.Lang + "/return/fixtures/" + c.Fixture,
			"templates/" + c.Lang + "/combos/ret/na.json", "templates/" + c.Lang + "/combos/ret/todo.json"}
	}
	return []string{"combos/" + c.Lang + "/fixtures/" + c.Fixture,
		"templates/" + c.Lang + "/combos/na.json", "templates/" + c.Lang + "/combos/na-string.json", "templates/" + c.Lang + "/combos/todo.json"}
}

// treeFallbackPaths are the fallback paths of a cell of a combos tree (xmod, async, dyn or nest): the tree's fixture and its own n/a and todo
// tables, and, for a tree that has the return direction, the return n/a table (form X), which is where its :ret cells get their state.
func (c Change) treeFallbackPaths(tree string) []string {
	t := "templates/" + c.Lang + "/combos/"
	out := []string{"combos/" + c.Lang + "/" + tree + "/fixtures/" + c.Fixture, t + tree + "/na.json", t + tree + "/todo.json"}
	if tree != "xmod" {
		out = append(out, t+"ret/na.json")
	}
	return out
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
	return ok && combos.IsXmod(ctx)
}

// isAsyncCell reports whether a coverage change is a cell of an async context (G18): "<lang>-<fixture>@<ctx>" or "@<ctx>:ret".
func (c Change) isAsyncCell() bool {
	ctx, _, ok := comboCoverage(c.Key)
	return ok && combos.IsAsync(ctx)
}

// isDynCell reports whether a coverage change is a cell of a dyn context (G22).
func (c Change) isDynCell() bool {
	ctx, _, ok := comboCoverage(c.Key)
	return ok && combos.IsDyn(ctx)
}

// isNestCell reports whether a coverage change is a cell of a nest context (G23): "<lang>-<fixture>@<outer>+<inner>" or "...:ret".
func (c Change) isNestCell() bool {
	ctx, _, ok := comboCoverage(c.Key)
	return ok && slices.Contains(combos.NestPairs(), ctx)
}

// isTryCell reports whether a coverage change is a cell of a try context (TRY-a): "<lang>-<fixture>@try-<form>".
func (c Change) isTryCell() bool {
	ctx, _, ok := comboCoverage(c.Key)
	return ok && slices.Contains(combos.TryContexts(c.Lang), ctx)
}

// isXmodRow reports whether a change is a row or a cell of the xmod or xwork context (G17), of an async context (G18), a dyn one (G22) or a
// nest one (G23): the contexts of the trees under combos/<lang>/ that add to fixtures that exist.
func (c Change) isXmodRow() bool {
	return strings.HasPrefix(c.Kind, "combo-xmod-") || strings.HasPrefix(c.Kind, "combo-async-") || strings.HasPrefix(c.Kind, "combo-dyn-") || strings.HasPrefix(c.Kind, "combo-nest-") || strings.HasPrefix(c.Kind, "combo-try-") ||
		(c.Kind == "coverage" && (c.isXmodCell() || c.isAsyncCell() || c.isDynCell() || c.isNestCell() || c.isTryCell()))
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
	case c.Class == Added && (c.isAxis() || c.isCodegen() || c.isLibrary()):
		return NewVariant // a pair of an axis, or a flow through generated code or a library, is a new variant of a flow that exists, not a new syntax or program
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
	pr      int
	class   string
	trailer string // the class of an explicit Truth-Reason trailer only
	prs     []PRRef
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
	if syntheticRe.MatchString(c.Subject) {
		title = ctx.PRTitle
		if msgs, err = ctx.Git.PRCommits(c.SHA); err != nil {
			return info, err
		}
	}
	for _, msg := range msgs {
		// A squash commit's body holds the message of every commit of the PR, so a trailer may be anywhere in it:
		// read them all, not the first one (it may be a class that does not exist).
		for _, m := range trailer.FindAllStringSubmatch(msg, -1) {
			if classes[m[1]] {
				info.class, info.trailer = m[1], m[1]
				return info, nil
			}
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
	for len(f)%3 != 0 {
		f = append(f, "") // TrimRight took the NULs of an empty body: GitHub's merge commit of a PR has none
	}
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

// grownCell reports a coverage change of an existing cell that only grew: the fields that differ are
// rows and carry, rows did not shrink, the carry set (values joined by "/") kept every old value,
// and something grew. A shrinking count, a lost carry value, any other field and any verdict change
// (state, flow, string) are not a grown cell: they stay unknown unless reasons.json names them.
func (c Change) grownCell() bool {
	if c.Kind != "coverage" || c.Class != Fields {
		return false
	}
	grew := false
	for f, nv := range c.New {
		ov := c.Old[f]
		switch f {
		case "rows":
			o, e1 := asInt(ov)
			n, e2 := asInt(nv)
			if e1 != nil || e2 != nil || n < o {
				return false
			}
			grew = grew || n > o
		case "carry":
			o, n := carrySet(ov), carrySet(nv)
			for v := range o {
				if !n[v] {
					return false
				}
			}
			grew = grew || len(n) > len(o)
		default:
			return false
		}
	}
	return grew
}

func asInt(v any) (int, error) {
	switch x := v.(type) {
	case json.Number:
		n, err := x.Int64()
		return int(n), err
	case int:
		return x, nil
	case float64:
		return int(x), nil
	}
	return 0, fmt.Errorf("not a number: %v", v)
}

func carrySet(v any) map[string]bool {
	m := map[string]bool{}
	if s, ok := v.(string); ok && s != "" {
		for _, p := range strings.Split(s, "/") {
			m[p] = true
		}
	}
	return m
}

// grownPaths are the files whose pull request may name the reason of a grown cell: the stdlib truth
// of the cell's kind, or (a cell of another tree) the files of paths().
func (c Change) grownPaths() []string {
	if stdCoverage(c) && c.Fixture != "" {
		return []string{"stdlib/" + c.Lang + "/truth/" + c.Fixture + ".*"}
	}
	return c.paths()
}

// settle is the end of Classify for one change: a grown cell, unknown, then release/reasons.json.
func settle(ctx Context, c *Change, reason string, useGit bool, prs map[string]prInfo) (string, error) {
	if reason == "" && c.grownCell() {
		reason = NewVariant
		if useGit {
			ps := c.grownPaths()
			key := "grown\x00" + strings.Join(ps, "\x00") // apart from Classify's lookups: those may hold a fallback's result for the same paths
			info, ok := prs[key]
			if !ok {
				var err error
				if info, err = lookupPR(ctx, ps); err != nil {
					return "", err
				}
				prs[key] = info
			}
			if info.pr != 0 {
				c.PR, c.PRs = info.pr, info.prs
			}
			if info.trailer != "" {
				reason = info.trailer
			}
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
	return reason, nil
}

// rowReasons are the classes of the pull requests that changed the rows of one fixture (moved rows aside), and the PR of the first.
type rowReasons struct {
	classes []string
	pr      int
}

func (r *rowReasons) add(c Change, class string) {
	for _, x := range r.classes {
		if x == class {
			return
		}
	}
	r.classes = append(r.classes, class)
	if r.pr == 0 {
		r.pr = c.PR
	}
}

// treeKey names the fixture of a change in its tree: a row and the coverage cell of its fixture have the same key.
// The tree is the language, and the part of the repository the fixture is in (basic, std, prog, one of the combo trees).
func (c Change) treeKey() string {
	tree := "base"
	switch {
	case c.Kind == "coverage":
		switch {
		case stdCoverage(c):
			tree = "std"
		case progCoverage(c):
			tree = "prog"
		case axisCoverage(c):
			tree = "axes"
		case codegenCoverage(c):
			tree = "codegen"
		case libraryCoverage(c):
			tree = "library"
		case c.isXmodCell():
			tree = "xmod"
		case c.isAsyncCell():
			tree = "async"
		case c.isDynCell():
			tree = "dyn"
		case c.isNestCell():
			tree = "nest"
		case c.isTryCell():
			tree = "try"
		case c.isRetCell():
			tree = "ret"
		case c.Ctx != "":
			tree = "combo"
		}
	case strings.HasPrefix(c.Kind, "std-"):
		tree = "std"
	case strings.HasPrefix(c.Kind, "prog-"):
		tree = "prog"
	case strings.HasPrefix(c.Kind, "axis-"):
		tree = "axes"
	case strings.HasPrefix(c.Kind, "codegen-"):
		tree = "codegen"
	case strings.HasPrefix(c.Kind, "library-"):
		tree = "library"
	case strings.HasPrefix(c.Kind, "combo-xmod-"):
		tree = "xmod"
	case strings.HasPrefix(c.Kind, "combo-async-"):
		tree = "async"
	case strings.HasPrefix(c.Kind, "combo-dyn-"):
		tree = "dyn"
	case strings.HasPrefix(c.Kind, "combo-nest-"):
		tree = "nest"
	case strings.HasPrefix(c.Kind, "combo-try-"):
		tree = "try"
	case strings.HasPrefix(c.Kind, "combo-ret-"):
		tree = "ret"
	case strings.HasPrefix(c.Kind, "combo-"):
		tree = "combo"
	}
	fx := strings.TrimPrefix(c.Fixture, "prog-") // a program's cell is "prog-<name>", its rows are "<name>"
	if tree != "prog" {
		fx = c.Fixture
	}
	if c.Ctx != "" {
		fx += "@" + c.Ctx // a row of one context does not decide the reason of another context's cell
	}
	return c.Lang + "/" + tree + "/" + fx
}
