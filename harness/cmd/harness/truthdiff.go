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

// runTruthDiff is truth-diff (docs/G12-PLAN.md §3.1).
//
//	harness truth-diff -old <ref> -new <ref> [-root .] [-format json|md] [-o file] [-kinds k,..] [-lang l,..]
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
	checkKeys := fs.Bool("check-keys", false, "not implemented yet")
	digest := fs.Bool("digest", false, "not implemented yet")
	allow := fs.String("allow", "", "-check-keys: not implemented yet")
	reasons := fs.String("reasons", "", "release/reasons.json: overrides every reason")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	usage := func(msg string) int {
		fmt.Fprintln(stderr, "truth-diff:", msg)
		return 2
	}
	switch {
	case *checkKeys || *digest || *allow != "":
		fmt.Fprintln(stderr, "truth-diff: -check-keys, -allow and -digest: not implemented yet")
		return 1
	case *format != "json" && *format != "md":
		return usage("-format must be json or md")
	case *oldRef == "" || *newRef == "":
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
		if ref == "WORKTREE" {
			continue
		}
		cmd := exec.Command("git", "rev-parse", "--verify", "--quiet", ref+"^{commit}")
		cmd.Dir = *root
		if err := cmd.Run(); err != nil {
			return usage(fmt.Sprintf("unknown ref %q", ref))
		}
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
	rctx := truthdiff.Context{Old: oldTree, New: newTree, OldRef: *oldRef, NewRef: *newRef, Toolchains: truthdiff.FingerprintReader{}, Git: truthdiff.ExecGitLog{Dir: *root}}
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
		write = truthdiff.WriteMarkdown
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
