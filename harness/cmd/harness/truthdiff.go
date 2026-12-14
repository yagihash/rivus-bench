package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/yagihash/rivus-bench/harness/truthdiff"
)

// runTruthDiff is truth-diff.
//
//	harness truth-diff -old <ref> -new <ref> [-root .] [-format json|md] [-o file] [-kinds k,..] [-lang l,..] [-max-bytes n -trim-note text]
//
// A ref is a git ref or WORKTREE. Exit 0 whatever the changes, 2 on a usage
// error, 1 on an I/O or parse error.
func runTruthDiff(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("truth-diff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	oldRef := fs.String("old", "", "the old ref (git ref or WORKTREE)")
	newRef := fs.String("new", "", "the new ref (git ref or WORKTREE)")
	root := fs.String("root", ".", "repository root")
	format := fs.String("format", "json", "json or md")
	out := fs.String("o", "", "write to this file instead of stdout")
	kinds := fs.String("kinds", "", "comma-separated kinds ("+strings.Join(truthdiff.Kinds(), ", ")+"); all when empty")
	langs := fs.String("lang", "", "comma-separated languages; all when empty")
	checkKeys := fs.Bool("check-keys", false, "print the keys of -old that -new lost and release/key-changes.json does not allow; exit 1 if there are any")
	digest := fs.Bool("digest", false, "print the digest of each kind of truth of -new (-old is not needed); -format json or md")
	allow := fs.String("allow", "", "-check-keys: the allow list (release/key-changes.json)")
	checkReasons := fs.Bool("check-reasons", false, "print the changes whose reason is unknown and how to name it; exit 1 if there are any")
	maxBytes := fs.Int("max-bytes", 0, "-format md: drop the per-row lists, largest group first, until the report fits this many bytes (0: no limit)")
	where := fs.String("trim-note", "", "-format md with -max-bytes: where the full report is, said in each trimmed group")
	reasons := fs.String("reasons", "", "release/reasons.json: overrides every reason")
	prTitle := fs.String("pr-title", "", "the title of the pull request when -new is GitHub's merge commit of it (its Conventional Commits prefix names the reason)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	formatSet := false
	fs.Visit(func(f *flag.Flag) { formatSet = formatSet || f.Name == "format" })
	if *digest && !formatSet {
		*format = "md" // a digest is a table unless -format json is given
	}
	usage := func(msg string) int {
		fmt.Fprintln(stderr, "truth-diff:", msg)
		return 2
	}
	switch {
	case *digest && (*oldRef != "" || *checkKeys || *allow != ""):
		var bad []string
		for _, f := range []struct {
			name string
			set  bool
		}{{"-old", *oldRef != ""}, {"-check-keys", *checkKeys}, {"-allow", *allow != ""}} {
			if f.set {
				bad = append(bad, f.name)
			}
		}
		return usage("-digest cannot be combined with " + strings.Join(bad, ", "))
	case *checkReasons && (*checkKeys || *digest):
		return usage("-check-reasons cannot be combined with -check-keys or -digest")
	case *allow != "" && !*checkKeys:
		return usage("-allow needs -check-keys")
	case (*maxBytes != 0 || *where != "") && *format != "md":
		return usage("-max-bytes and -trim-note need -format md")
	case *format != "json" && *format != "md":
		return usage("-format must be json or md")
	case *digest && *newRef == "":
		return usage("-digest needs -new")
	case !*digest && (*oldRef == "" || *newRef == ""):
		return usage("-old and -new are required")
	}
	var names, langList []string
	if *kinds != "" {
		names = strings.Split(*kinds, ",")
		known := map[string]bool{}
		for _, k := range truthdiff.Kinds() {
			known[k] = true
		}
		seen := map[string]bool{}
		for _, n := range names {
			if !known[n] {
				return usage(fmt.Sprintf("unknown kind %q (have %s)", n, strings.Join(truthdiff.Kinds(), ", ")))
			}
			if seen[n] {
				return usage(fmt.Sprintf("kind %q given twice", n))
			}
			seen[n] = true
		}
	}
	if *langs != "" {
		langList = strings.Split(*langs, ",")
		seen := map[string]bool{}
		for _, l := range langList {
			if l != "go" && l != "dart" && l != "rust" {
				return usage(fmt.Sprintf("unknown language %q (have go, dart, rust)", l))
			}
			if seen[l] {
				return usage(fmt.Sprintf("language %q given twice", l))
			}
			seen[l] = true
		}
	}
	for _, ref := range []string{*oldRef, *newRef} {
		if ref == "WORKTREE" || ref == "" {
			continue
		}
		cmd := exec.Command("git", "rev-parse", "--verify", "--quiet", ref+"^{commit}")
		cmd.Dir = *root
		if err := cmd.Run(); err != nil {
			return usage(fmt.Sprintf("unknown ref %q", ref))
		}
	}
	if *digest {
		d, err := truthdiff.Digests(truthdiff.TreeOf(*newRef, *root), names)
		if err == nil {
			var buf bytes.Buffer
			if err = truthdiff.WriteDigests(&buf, *newRef, d, *format == "json"); err == nil {
				stdout.Write(buf.Bytes())
				return 0
			}
		}
		fmt.Fprintln(stderr, "truth-diff:", err)
		return 1
	}
	oldTree, newTree := truthdiff.TreeOf(*oldRef, *root), truthdiff.TreeOf(*newRef, *root)
	changes, warns, err := truthdiff.DiffW(oldTree, newTree, names)
	if err != nil {
		fmt.Fprintln(stderr, "truth-diff:", err)
		return 1
	}
	for _, w := range warns {
		fmt.Fprintf(stderr, "truth-diff: warning: %s: %s\n", w.Kind, w.Msg)
	}
	if *checkKeys {
		var list []truthdiff.KeyChange
		if *allow != "" {
			if list, err = truthdiff.LoadKeyChanges(*allow); err != nil {
				fmt.Fprintln(stderr, "truth-diff:", err)
				return 1
			}
		}
		lost := truthdiff.RemovedKeys(truthdiff.FilterLang(changes, langList...), list)
		for _, c := range lost {
			fmt.Fprintf(stdout, "removed %s %s\n", c.Kind, c.Key)
		}
		if len(lost) > 0 {
			fmt.Fprintf(stderr, "truth-diff: %d key(s) of %s are gone from %s and not in the allow list (release/key-changes.json)\n", len(lost), *oldRef, *newRef)
			return 1
		}
		return 0
	}
	rctx := truthdiff.Context{Old: oldTree, New: newTree, OldRef: *oldRef, NewRef: *newRef, Toolchains: truthdiff.FingerprintReader{}, Git: truthdiff.ExecGitLog{Dir: *root}, PRTitle: *prTitle}
	if *reasons != "" {
		if rctx.Overrides, err = truthdiff.LoadReasons(*reasons); err != nil {
			fmt.Fprintln(stderr, "truth-diff:", err)
			return 1
		}
	}
	if err := truthdiff.Classify(changes, rctx); err != nil {
		fmt.Fprintln(stderr, "truth-diff:", err)
		return 1
	}
	if *checkReasons {
		return reportUnknownReasons(truthdiff.FilterLang(changes, langList...), stdout, stderr)
	}
	var buf bytes.Buffer
	rep := truthdiff.Report{Old: *oldRef, New: *newRef, Kinds: names, Langs: langList, Changes: truthdiff.FilterLang(changes, langList...)}
	if rep.OldToolchains, err = truthdiff.ToolchainInfos(oldTree); err == nil {
		rep.NewToolchains, err = truthdiff.ToolchainInfos(newTree)
	}
	if err != nil {
		fmt.Fprintln(stderr, "truth-diff:", err)
		return 1
	}
	keep := func(l string) bool { return len(langList) == 0 || slices.Contains(langList, l) }
	rep.Toolchains = map[string]string{}
	for _, m := range []map[string]truthdiff.ToolchainInfo{rep.OldToolchains, rep.NewToolchains} {
		for l := range m {
			if !keep(l) {
				delete(m, l)
			}
		}
	}
	for l, i := range rep.NewToolchains {
		rep.Toolchains[l] = i.Toolchain
	}
	write := truthdiff.WriteJSON
	if *format == "md" {
		if rep.Digests, err = truthdiff.Digests(newTree, names); err != nil {
			fmt.Fprintln(stderr, "truth-diff:", err)
			return 1
		}
		write = func(w io.Writer, r truthdiff.Report) error {
			return truthdiff.WriteMarkdownBudget(w, r, *maxBytes, *where)
		}
	}
	if err := write(&buf, rep); err != nil {
		fmt.Fprintln(stderr, "truth-diff:", err)
		return 1
	}
	if *out != "" {
		if err := os.WriteFile(*out, buf.Bytes(), 0o644); err != nil {
			fmt.Fprintln(stderr, "truth-diff:", err)
			return 1
		}
		return 0
	}
	stdout.Write(buf.Bytes())
	return 0
}

// reportUnknownReasons prints each fixture whose changed rows have the reason unknown, and the two ways to
// name it. A Truth-Reason only in a PR body is lost on squash: it must be a commit trailer.
func reportUnknownReasons(changes []truthdiff.Change, stdout, stderr io.Writer) int {
	n := map[string]int{}
	var keys []string
	for _, c := range changes {
		if c.Reason != truthdiff.Unknown {
			continue
		}
		k := c.Kind + " " + c.Lang + " " + c.Fixture
		if n[k] == 0 {
			keys = append(keys, k)
		}
		n[k]++
	}
	slices.Sort(keys)
	for _, k := range keys {
		fmt.Fprintf(stdout, "unknown %s (%d rows)\n", k, n[k])
	}
	if len(keys) == 0 {
		return 0
	}
	fmt.Fprintf(stderr, "truth-diff: %d fixture(s) changed with the reason unknown. Add a `Truth-Reason: <class>` trailer to a commit of the PR "+
		"(a trailer only in the PR body is lost on squash), or an entry to release/reasons.json after the merge (see .claude/rules/truth-reason.md)\n", len(keys))
	return 1
}
