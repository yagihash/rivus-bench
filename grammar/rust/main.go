// Command rust lists the grammar productions of the Rust Reference that ships with
// the toolchain (the `rust-docs` rustup component), one `Chapter.Production` per line,
// sorted and de-duplicated.
//
// Usage (from the repository root):
//
//	go run ./grammar/rust > grammar/rust/kinds.txt
//	go run ./grammar/rust -operators > grammar/rust/operators.txt   # the variants split by machine
//	go run ./grammar/rust -reference <dir>   # a Reference directory instead of the toolchain's
//
// Chapter is the path of the chapter's HTML file below the Reference directory
// without ".html" (for example `expressions/loop-expr`). print.html (all chapters
// in one page) and grammar.html (the summary, ids `grammar-summary…`) repeat the
// chapters' productions and are skipped.
//
// Why the Reference. On stable Rust there is no kind list from the compiler: rustc's ast::ExprKind etc. (via
// rustc_private / -Zunpretty) are nightly-only, and a lister on nightly would need a second toolchain in CI
// (the fixtures themselves stay stable); syn's enums are a third-party grammar that lags new syntax too, and
// adds a build dependency to a repository that has none. The Reference shipped with the toolchain (the
// `rust-docs` rustup component, share/doc/rust/html/reference/*.html, versioned with the toolchain) is
// mechanical, stable and needs no dependency. It is documentation, not the compiler: the grammar may lag
// behind rustc by a release. rust-toolchain.toml lists rust-docs in `components` (the runner's profile may be
// minimal), and CI pins the toolchain by version. The list comes from the toolchain selected by
// /rust-toolchain.toml; a different Reference changes kinds.txt. This lister is stdlib only (regexp, os).
//
// Productions are not one-to-one with rustc kinds (IfExpression covers if, if let and let-chains;
// ArithmeticOrLogicalExpression is one production for 10 operators). That is what the split is for (below).
// Macros: macro_rules! definition and invocation (statement / expression / item position) are grammar rows;
// the std macros (println!, vec!, assert!, panic!, matches!, format!), which are not syntax but whose
// expansions have control flow and implicit calls (Display::fmt), are `source: trap` rows.
//
// The lister depends on the Reference's markup (`<span .. id="grammar-Name">..</span> →`), so a markup change
// must not shorten the list silently. It fails when a chapter has a syntax block (an element with
// class="grammar-..") but yields no production, and when it lists more than 5 productions fewer than the
// committed kinds.txt (the baseline; the default is read from the module root, so the working directory does
// not matter; read from HEAD when the shell redirect has just emptied the file; a missing file is an error;
// `-baseline ""` turns the check off). It also fails when it finds no production at all. The lister picks up
// only ids that are production definitions, the left-hand side of a `→` rule in a syntax block;
// `notation.visualizations` (a heading anchor in the notation text, no rule) is therefore not listed, with no
// exclusion list. The lexical chapters are one list (grammar/rust/lexical), from which the coverage
// categories take their rules too. `go test ./grammar/rust` fails when kinds.txt no longer matches the
// toolchain's Reference. Its tests that read the Reference use the toolchain that /rust-toolchain.toml pins and
// fail in CI without it or without rust-docs; they skip only in a local run.
//
// Table form and split rule (the checks are in harness/table; `check-grammar -lang rust` runs them). A Rust
// row's kind is the Reference id as the lister prints it (expressions/if-expr.IfExpression);
// templates/rust/rows/ names the file with `/` written `__`
// (expressions__if-expr.IfExpression.json). A production that is not one-to-one with the run-time forms (an
// alternation of forms, or one production for several operators) becomes variant rows, one per form that
// differs in control flow or calls, named after the form (IfExpression#if, #if-let, #let-chain). Only the rows
// being built are split, and when they are built: the control-flow productions (IfExpression, the loop
// productions and LoopLabel, MatchExpression, BreakExpression, ContinueExpression, ReturnExpression,
// TryPropagationExpression) were split first; the other productions keep one `-` row and are split when their
// templates are written (a split row needs a reason on at least one row). Hand splits stay hand: IfExpression,
// the loops, MatchExpression, closures, calls and so on are not alternations of one token each; a person names
// their forms, as `split: hand` rows. Among them: loops (loop with value / while / while let / for / labeled);
// if (plain / if let / let-chain; `let else` is a statement); match (guard, @ binding, or-pattern, range
// pattern); OperatorExpression by operator (arithmetic traits, comparison traits, lazy boolean, `?` on Result /
// Option, deref * with Deref, borrow, cast as); closures by capture (Fn / FnMut / FnOnce, move); calls
// (function, method, trait method, dyn trait object, generic, closure call, associated function, UFCS path);
// async block, .await; unsafe / const blocks; items (fn, struct, enum, impl, trait, impl Drop, const, static,
// mod, use, type, union, extern); impl Trait in argument / return position.
//
// Machine splits. Some productions are one alternation of forms that the Reference itself lists, so their
// variant rows are made by the lister and no person lists them: expressions/literal-expr.LiteralExpression
// (one variant per literal kind), patterns.LiteralPattern and expressions/operator-expr.{ArithmeticOrLogical,
// Comparison, CompoundAssignment}Expression (one per operator). `-operators` reads the alternatives of each
// production's right-hand side in the Reference HTML of the pinned rust-docs and writes `<Kind> <lexeme>`
// lines (the form of Dart's operators.txt, read by table.ParseOperators); the list of which productions is
// splitProductions in split.go. The lexeme is the operator (+, <<=) or the Reference's token name
// (CHAR_LITERAL, true). The variant is table.OperatorVariant of it: symbols spelled by symbolNames (+ is
// plus, <<= is lt-lt-eq, & is amp), token names lower-cased with _ as - (raw-c-string-literal), keywords as they
// are; all fit [a-z0-9-]. The rows are `split: machine`, todo until their templates exist. LiteralPattern's
// optional `-` is not a variant: it takes the alternatives of LiteralExpression (taken from that production,
// not copied), and the `-` is part of the pattern, not a Neg::neg call, so -1 and 1 have the same control flow
// and calls; the template of the integer and float variants uses a negative literal. check-grammar fails when a
// machine row is not in operators.txt, when a listed variant has no row, and when such a kind has a hand or
// unsplit `-` row (table.ValidateOperators, ValidateMachineKinds). scripts/ci/rust.sh regenerates the list and
// fails on a diff.
//
// Lexical chapters, parts and alternations are n/a mechanically: see the doc of package lexical and
// harness/table/part.go.
//
// Format of kinds.txt: `Chapter.Production`, sorted and de-duplicated, one per line; Chapter is the chapter's
// HTML path below the Reference without .html (expressions/loop-expr).
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// productionID matches the definition of a production: the left-hand side of a `→` rule
// in a syntax block, `<span … id="grammar-Name" …>Name</span> →`; Name is letters, digits and `_`.
// Other elements with an id `grammar-…` (a heading's anchor, for example `grammar-visualizations`
// in notation.html) are not productions and are not picked up. References to a production are
// links (`href="#grammar-Name"`), not ids.
var productionID = regexp.MustCompile(`<span\b[^>]*\bid="grammar-([A-Za-z0-9_]+)"[^>]*>(?:<a\b[^>]*>[^<]*</a>|[^<]*)</span>[\s\x{a0}]*→`)

// grammarBlock marks a chapter that has a syntax block (any `class="grammar-…"` element). A chapter
// with one that yields no production means the markup of the definitions changed.
var grammarBlock = regexp.MustCompile(`class="grammar-`)

// maxDrop is how many productions fewer than the committed kinds.txt the lister may list before it fails.
const maxDrop = 5

// skipped are the pages that repeat the chapters' productions.
var skipped = map[string]bool{"print.html": true, "grammar.html": true}

// referenceDir returns the Reference of the toolchain `rustc` on PATH.
func referenceDir() (string, error) {
	out, err := exec.Command("rustc", "--print", "sysroot").Output()
	if err != nil {
		return "", fmt.Errorf("rustc --print sysroot: %w", err)
	}
	return filepath.Join(strings.TrimSpace(string(out)), "share", "doc", "rust", "html", "reference"), nil
}

// productions walks the chapter files below dir and returns the sorted,
// de-duplicated `Chapter.Production` lines. It fails when there are none.
func productions(dir string) ([]string, error) {
	if _, err := os.Stat(dir); err != nil {
		return nil, fmt.Errorf("Reference not found (is the rust-docs component installed?): %w", err)
	}
	var out, lost []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() || !strings.HasSuffix(rel, ".html") || skipped[rel] {
			return nil
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		chapter := strings.TrimSuffix(rel, ".html")
		found := productionID.FindAllSubmatch(b, -1)
		for _, m := range found {
			out = append(out, chapter+"."+string(m[1]))
		}
		if len(found) == 0 && grammarBlock.Match(b) {
			lost = append(lost, chapter)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(lost) > 0 {
		return nil, fmt.Errorf("chapters with a grammar block but no production (the Reference format changed): %s", strings.Join(lost, ", "))
	}
	slices.Sort(out)
	out = slices.Compact(out)
	if len(out) == 0 {
		return nil, fmt.Errorf("no grammar productions (id=\"grammar-…\") found in %s: the Reference format changed", dir)
	}
	return out, nil
}

// readBaseline returns the committed list at path. The documented `go run ./grammar/rust > grammar/rust/kinds.txt`
// empties the file before the lister runs, so an empty file is read from HEAD (git show) instead. A missing
// file is an error: a check that is skipped silently checks nothing.
func readBaseline(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("baseline: %w (-baseline \"\" turns the check off)", err)
	}
	if len(bytes.TrimSpace(b)) > 0 {
		return string(b), nil
	}
	cmd := exec.Command("git", "show", "HEAD:./"+filepath.Base(path))
	cmd.Dir = filepath.Dir(path)
	out, err := cmd.Output()
	if err != nil || len(bytes.TrimSpace(out)) == 0 {
		return "", fmt.Errorf("baseline %s is empty and not in HEAD either (-baseline \"\" turns the check off)", path)
	}
	return string(out), nil
}

// checkDrop fails when lines has more than maxDrop fewer productions than the committed list at
// baseline. An empty baseline path turns the check off.
func checkDrop(lines []string, baseline string) error {
	if baseline == "" {
		return nil
	}
	b, err := readBaseline(baseline)
	if err != nil {
		return err
	}
	if n := len(strings.Split(strings.TrimSpace(b), "\n")); len(lines) < n-maxDrop {
		return fmt.Errorf("%d productions, %d in %s (more than %d fewer): the Reference format changed?", len(lines), n, baseline, maxDrop)
	}
	return nil
}

// moduleRoot returns the directory with go.mod, searching upwards from the current directory.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found above the current directory; pass -baseline")
		}
		dir = parent
	}
}

func write(w io.Writer, dir string, operators bool, baseline string) error {
	if dir == "" {
		var err error
		if dir, err = referenceDir(); err != nil {
			return err
		}
	}
	list := productions
	if operators {
		list = splitList
	}
	lines, err := list(dir)
	if err != nil {
		return err
	}
	if !operators {
		if err := checkDrop(lines, baseline); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintln(w, strings.Join(lines, "\n"))
	return err
}

func main() {
	dir := flag.String("reference", "", "Reference directory (default: from `rustc --print sysroot`)")
	operators := flag.Bool("operators", false, "print the machine-split variants (operators.txt) instead of the productions")
	baseline := flag.String("baseline", "", "committed list the production count is checked against (default: grammar/rust/kinds.txt in the module root; \"\" turns the check off)")
	flag.Parse()
	set := false
	flag.Visit(func(f *flag.Flag) { set = set || f.Name == "baseline" })
	if !set && !*operators {
		root, err := moduleRoot()
		if err != nil {
			fmt.Fprintln(os.Stderr, "rust:", err)
			os.Exit(1)
		}
		*baseline = filepath.Join(root, "grammar", "rust", "kinds.txt")
	}
	if err := write(os.Stdout, *dir, *operators, *baseline); err != nil {
		fmt.Fprintln(os.Stderr, "rust:", err)
		os.Exit(1)
	}
}
