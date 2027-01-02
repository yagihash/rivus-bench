// Command harness is the single entry point of the benchmark tooling.
//
//	harness check-grammar -lang go [-root .] [-no-todo]
//	harness check-experiments -lang dart [-root .]
//	harness generate -lang go|dart|rust [-root .]
//	harness coverage [-o dir | -site dir] [-root .]
//	harness gen-scale -lang go|dart|rust -shape S -n N -out dir | -committed -lang L
//	harness check-scale -lang L [-only globs] | -dir dir
//	harness truth-diff -old ref -new ref [-root .] [-format json] [-o file] [-kinds k,..] [-lang l,..]
//	harness gen-axes -lang go|dart|rust [-root .]  ; the fixtures of the axes set (G24)
//	harness gen-codegen -lang go|dart|rust [-root .]  ; the fixtures of the codegen set (G29)
//	harness gen-library -lang go [-root .]  ; the fixtures of the library set (harness/library)
//	harness take-truth|check-grammar -lang go -set library [-root .]  ; the truth of the library set, and its check against the tree
//	harness gen-programs -lang go|dart|rust [-root .]  ; check-grammar -set programs checks it
//	harness take-truth -lang go|dart|rust [-root .] [-twice=true] [-j n] [-only globs] [-skip-unchanged] [-arch-only] [-verify-inputs] [-timings file|-]
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yagihash/rivus-bench/harness/combos"
	"github.com/yagihash/rivus-bench/harness/coverage"
	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
	"github.com/yagihash/rivus-bench/harness/toolver"
	"github.com/yagihash/rivus-bench/harness/truth"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr *os.File) int {
	if len(args) > 0 && args[0] == "truth-diff" {
		return runTruthDiff(args[1:], stdout, stderr)
	}
	if len(args) > 0 && args[0] == "gen-programs" {
		return runGenPrograms(args[1:], stderr)
	}
	if len(args) > 0 && args[0] == "gen-stdlib" {
		return runGenStdlib(args[1:], stderr)
	}
	if len(args) > 0 && args[0] == "gen-axes" {
		return runGenAxes(args[1:], stderr)
	}
	if len(args) > 0 && args[0] == "gen-codegen" {
		return runGenCodegen(args[1:], stderr)
	}
	if len(args) > 0 && args[0] == "gen-library" {
		return runGenLibrary(args[1:], stderr)
	}
	if len(args) > 0 && args[0] == "gen-combos" {
		return runGenCombos(args[1:], stderr)
	}
	if len(args) > 0 && (args[0] == "gen-scale" || args[0] == "check-scale") {
		return runScale(args[0], args[1:], stdout, stderr)
	}
	if len(args) == 0 || (args[0] != "check-grammar" && args[0] != "generate" && args[0] != "coverage" && args[0] != "take-truth" && args[0] != "check-experiments") {
		fmt.Fprintln(stderr, "usage: harness check-grammar|generate|take-truth|check-experiments -lang <go|dart|rust> [-root dir]\n       harness coverage (-o dir | -site dir) [-root dir]\n       harness gen-scale|check-scale -lang <go|dart|rust> ... (see harness gen-scale -h)")
		return 2
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(stderr)
	lang := fs.String("lang", "", "language")
	root := fs.String("root", ".", "repository root")
	twice := fs.Bool("twice", true, "take-truth: take the truth twice and fail if the takes differ")
	timings := fs.String("timings", "", "take-truth -lang rust: write the build and run seconds per fixture (JSON lines, then a summary line) to this file, \"-\" for stderr, and print the slowest 20 as a table on stderr")
	only := fs.String("only", "", "take-truth: take only the fixtures whose directory name matches one of these globs (comma-separated); the other fixtures' truth files are left as they are")
	skip := fs.Bool("skip-unchanged", false, "take-truth -lang rust: do not take a fixture whose input hash equals the one in truth/rust/<id>.inputs (the shared one: _inputs.json) and whose truth files exist")
	archOnly := fs.Bool("arch-only", false, "take-truth -lang rust: take only the rows with an `arch` (taken on their machine; elsewhere left as committed)")
	audit := fs.Int("audit-inputs", 0, "take-truth -lang rust -skip-unchanged: also take n fixtures that it would skip, picked by sha256(-audit-seed + id), and fail if a truth file differs")
	auditSeed := fs.String("audit-seed", "", "take-truth -audit-inputs: the seed of the pick (the head of the pull request)")
	verify := fs.Bool("verify-inputs", false, "take-truth -lang rust: recompute the input hashes and fail when truth/rust/_inputs.json or an <id>.inputs file disagrees with the files; builds nothing")
	set := fs.String("set", "", "take-truth, check-grammar: \"combos\" works on combos/<lang> (fixtures and truth of the combinations), \"combos-ret\" on combos/<lang>/return (the return direction), \"combos-xmod\" on combos/<lang>/xmod (G17), \"combos-async\" on combos/<lang>/async (G18), \"combos-dyn\" on combos/<lang>/dyn (G22) instead of fixtures/<lang> and truth/<lang>; \"axes\" works on axes/<lang> (G24), \"codegen\" on codegen/<lang> (G29), \"library\" on library/<lang> (Go)")
	jobs := fs.Int("j", 0, "take-truth: number of workers (default: $RIVUS_BENCH_JOBS, else the number of CPUs when $CI is set, else at most 4); each worker starts toolchain processes, so use a small number on a local machine")
	noTodo := fs.Bool("no-todo", false, "check-grammar: fail when a row, a combos, programs, axes or codegen cell is todo (with -set: the cells of that set; not for combos-xmod, stdlib), or has flow truth no: todo")
	out := fs.String("o", "", "coverage: output directory for COVERAGE.md and coverage.json")
	site := fs.String("site", "", "coverage: output directory for the GitHub Pages site (index.html, COVERAGE.md, coverage.json, badges/*.json)")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	truth.JobsFlag = *jobs
	if *set != "" && *noTodo && args[0] == "check-grammar" {
		// -no-todo with -set: the set's own cells must have no todo (coverage.CheckSetNoTodo); the set's usual check follows.
		errs, ok := coverage.CheckSetNoTodo(*root, *lang, *set)
		if ok && (*lang == "go" || *lang == "dart" || *lang == "rust") {
			if len(errs) > 0 {
				fmt.Fprintln(stderr, joinLines(errs))
				fmt.Fprintf(stderr, "check-grammar %s -set %s -no-todo: %d problem(s)\n", *lang, *set, len(errs))
				return 1
			}
			*noTodo = false
		}
	}
	if *set == "programs" {
		if args[0] == "take-truth" && (*lang == "go" || *lang == "dart" || *lang == "rust") && !*noTodo && *timings == "" && !*skip && !*archOnly && !*verify {
			return runTakePrograms(*lang, *root, *only, *twice, stderr)
		}
		if args[0] != "check-grammar" || (*lang != "go" && *lang != "dart" && *lang != "rust") || *noTodo || *only != "" || *timings != "" || *skip || *archOnly || *verify {
			fmt.Fprintln(stderr, args[0]+": -set programs is for check-grammar with -lang and -root, and for take-truth -lang go, dart or rust with -root, -only and -twice")
			return 2
		}
		return runCheckPrograms(*lang, *root, stdout, stderr)
	}
	if *set == "axes" {
		if (args[0] != "check-grammar" && args[0] != "take-truth") || *noTodo || *timings != "" || *skip || *archOnly || *verify || (args[0] == "check-grammar" && *only != "") {
			fmt.Fprintln(stderr, args[0]+": -set axes is for check-grammar with -lang and -root, and for take-truth with -lang, -root, -only and -twice")
			return 2
		}
		return runAxes(args[0], *lang, *root, *only, *twice, stdout, stderr)
	}
	if *set == "codegen" {
		if (args[0] != "check-grammar" && args[0] != "take-truth") || *noTodo || *timings != "" || *skip || *archOnly || *verify || (args[0] == "check-grammar" && *only != "") {
			fmt.Fprintln(stderr, args[0]+": -set codegen is for check-grammar with -lang and -root, and for take-truth with -lang, -root, -only and -twice")
			return 2
		}
		return runCodegen(args[0], *lang, *root, *only, *twice, stdout, stderr)
	}
	if *set == "library" {
		if (args[0] != "check-grammar" && args[0] != "take-truth") || *noTodo || *timings != "" || *skip || *archOnly || *verify || (args[0] == "check-grammar" && *only != "") {
			fmt.Fprintln(stderr, args[0]+": -set library is for check-grammar with -lang and -root, and for take-truth with -lang, -root, -only and -twice")
			return 2
		}
		return runLibrary(args[0], *lang, *root, *only, *twice, stdout, stderr)
	}
	if *set == "stdlib" {
		if (args[0] != "check-grammar" && args[0] != "take-truth") || (*lang != "go" && *lang != "dart" && *lang != "rust") || *noTodo || *timings != "" || *skip || *archOnly || *verify || (args[0] == "check-grammar" && *only != "") {
			fmt.Fprintln(stderr, args[0]+": -set stdlib is for check-grammar with -lang and -root, and for take-truth -lang go, dart and rust with -root, -only and -twice")
			return 2
		}
		if args[0] == "take-truth" {
			return runTakeStdlib(*lang, *root, *only, *twice, stderr)
		}
		return runCheckStdlib(*lang, *root, stdout, stderr)
	}
	if *set != "" {
		if (*set != "combos" && *set != "combos-ret" && *set != "combos-xmod" && *set != "combos-async" && *set != "combos-dyn" && *set != "combos-nest" && *set != "combos-try") || (args[0] != "take-truth" && args[0] != "check-grammar") || *lang == "" || *noTodo || *timings != "" || *skip || *archOnly || *verify {
			fmt.Fprintln(stderr, args[0]+": -set combos, -set combos-ret, -set combos-xmod, -set combos-async, -set combos-dyn, -set combos-nest and -set combos-try are for take-truth (with -lang, -root, -only, -twice) and check-grammar (with -lang, -root)")
			return 2
		}
		return runCombos(args[0], *lang, *root, *only, *twice, *set, stdout, stderr)
	}
	if *noTodo && args[0] != "check-grammar" {
		fmt.Fprintln(stderr, args[0]+": -no-todo is for check-grammar only")
		return 2
	}
	if *only != "" && args[0] != "take-truth" {
		fmt.Fprintln(stderr, args[0]+": -only is for take-truth only")
		return 2
	}
	if args[0] == "coverage" && *site != "" {
		if err := coverage.WriteSite(*root, *site); err != nil {
			fmt.Fprintln(stderr, "coverage:", err)
			return 1
		}
		return 0
	}
	if args[0] == "coverage" {
		if *out == "" {
			fmt.Fprintln(stderr, "coverage: -o or -site is required")
			return 2
		}
		if err := coverage.WriteDir(*root, *out); err != nil {
			fmt.Fprintln(stderr, "coverage:", err)
			return 1
		}
		return 0
	}
	if *lang == "" {
		fmt.Fprintln(stderr, args[0]+": -lang is required")
		return 2
	}
	if args[0] == "check-experiments" {
		if *lang != "dart" {
			fmt.Fprintln(stderr, "check-experiments: only -lang dart is supported")
			return 2
		}
		rows, err := table.LoadDir(filepath.Join(*root, "templates", *lang, "rows"))
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if errs := table.CheckExperiments(*root, *lang, rows); len(errs) > 0 {
			for _, e := range errs {
				fmt.Fprintln(stderr, e)
			}
			return 1
		}
		return 0
	}
	if args[0] == "take-truth" {
		l, ok := truth.Langs[*lang]
		if !ok {
			fmt.Fprintln(stderr, "take-truth: only -lang go, dart and rust are supported")
			return 2
		}
		if *timings != "" && *lang != "rust" {
			fmt.Fprintln(stderr, "take-truth: -timings is for -lang rust only")
			return 2
		}
		var tm *truth.Timings
		if *timings != "" {
			tm = &truth.Timings{}
		}
		if *verify {
			if *lang != "rust" || *skip || *only != "" || *timings != "" {
				fmt.Fprintln(stderr, "take-truth: -verify-inputs is for -lang rust only, and takes no -only, -skip-unchanged or -timings")
				return 2
			}
			msgs, err := truth.VerifyInputs(*root, l)
			if err != nil {
				fmt.Fprintln(stderr, "take-truth "+*lang+":", err)
				return 1
			}
			for _, m := range msgs {
				fmt.Fprintln(stderr, m)
			}
			if len(msgs) > 0 {
				fmt.Fprintf(stderr, "take-truth rust -verify-inputs: %d problem(s)\n", len(msgs))
				return 1
			}
			return 0
		}
		toolver.Warn(stderr, *lang, toolver.MetaPath(*root, "", *lang))
		opt := truth.TakeOptions{Timings: tm, Only: truth.SplitOnly(*only), Index: *lang == "rust", Skip: *skip, ArchOnly: *archOnly, Audit: *audit, AuditSeed: *auditSeed}
		if *archOnly && *lang != "rust" {
			fmt.Fprintln(stderr, "take-truth: -arch-only is for -lang rust only")
			return 2
		}
		if *audit > 0 && !*skip {
			fmt.Fprintln(stderr, "take-truth: -audit-inputs goes with -skip-unchanged")
			return 2
		}
		if *skip && *lang != "rust" {
			fmt.Fprintln(stderr, "take-truth: -skip-unchanged is for -lang rust only")
			return 2
		}
		opt.Stats = &truth.TakeStats{}
		if *only != "" && len(opt.Only) == 0 {
			fmt.Fprintln(stderr, "take-truth: -only has no pattern")
			return 2
		}
		if *twice {
			// both takes run the same builds: only the runs can differ between two takes of the same sources
			b, err := truth.NewBuilds()
			if err != nil {
				fmt.Fprintln(stderr, "take-truth "+*lang+":", err)
				return 1
			}
			defer b.Close()
			opt.Builds = b
		}
		take := func(root string) (map[string][]byte, error) {
			o := opt
			o.Timings, o.Stats = nil, nil
			return truth.TakeWith(root, l, o)
		}
		start := time.Now()
		// with -twice only the first take is timed
		files, err := truth.TakeWith(*root, l, opt)
		wall := time.Since(start)
		if err == nil && *twice {
			var again map[string][]byte
			if again, err = take(*root); err == nil {
				err = truth.Same(files, again)
			}
		}
		if err == nil && *lang == "dart" {
			// The calls to constructors without a body are read from the source, not observed (docs/SPEC.md §2.2).
			var derived map[string][]string
			if derived, err = truth.DartDerivedCalls(*root); err == nil {
				err = truth.MergeDerivedCalls(files, derived)
			}
		}
		if err == nil {
			err = truth.WriteLang(*root, *lang, files)
		}
		if err == nil && *lang == "dart" {
			var list []byte
			if list, err = truth.DartBodilessCtors(*root); err == nil {
				err = os.WriteFile(filepath.Join(*root, "truth", "dart", truth.BodilessCtorsFile), list, 0o644)
			}
		}
		if err == nil && *archOnly && opt.Stats.Taken == 0 {
			fmt.Fprintf(stderr, "take-truth rust -arch-only: nothing taken: this host is %s, and the `arch` rows of other machines are left as committed\n", table.HostArch())
		}
		if err == nil && *lang == "rust" {
			fmt.Fprintf(stderr, "take-truth rust: took %d fixtures, left %d as committed\n", opt.Stats.Taken, opt.Stats.Left)
		}
		if err == nil && tm != nil {
			err = writeTimings(*timings, *root, tm, wall, stderr)
		}
		if err != nil {
			fmt.Fprintln(stderr, "take-truth "+*lang+":", err)
			return 1
		}
		return 0
	}
	if args[0] == "generate" {
		if *lang != "go" && *lang != "dart" && *lang != "rust" {
			fmt.Fprintln(stderr, "generate: only -lang go, dart and rust are supported")
			return 2
		}
		if errs := gen.Generate(*root, *lang); len(errs) > 0 {
			for _, e := range errs {
				fmt.Fprintln(stderr, e)
			}
			fmt.Fprintf(stderr, "generate %s: %d problem(s)\n", *lang, len(errs))
			return 1
		}
		if err := coverage.Write(*root); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	rows, err := table.LoadDir(filepath.Join(*root, "templates", *lang, "rows"))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	kinds, err := table.LoadKinds(filepath.Join(*root, "grammar", *lang, "kinds.txt"))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	errs := table.Validate(rows, kinds)
	errs = append(errs, table.ValidatePartReasons(rows)...)
	if *noTodo {
		ms, err := table.LoadMeaningDir(filepath.Join(*root, "templates", *lang, "meaning"))
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		errs = append(errs, coverage.CheckNoTodo(rows, ms)...)
		errs = append(errs, coverage.CheckCombosNoTodo(*root, *lang)...)
		errs = append(errs, coverage.CheckProgramsNoTodo(*root, *lang)...)
		errs = append(errs, coverage.CheckAxesNoTodo(*root, *lang)...)
		errs = append(errs, coverage.CheckCodegenNoTodo(*root, *lang)...)
	}
	if *lang == "rust" {
		errs = append(errs, table.ValidateLexical(rows)...)
		errs = append(errs, table.ValidateArch(*root, "rust", rows)...)
		out, err := exec.Command("rustc", "--print", "sysroot").Output()
		if err != nil {
			fmt.Fprintln(stderr, "rustc --print sysroot:", err)
			return 1
		}
		rhs, err := table.LoadReferenceRHS(filepath.Join(strings.TrimSpace(string(out)), "share", "doc", "rust", "html", "reference"))
		if err != nil {
			fmt.Fprintln(stderr, err, "(is the rust-docs component installed?)")
			return 1
		}
		errs = append(errs, table.ValidatePartCovers(rows, rhs)...)
		ops, err := table.LoadOperators(filepath.Join(*root, "grammar", "rust", "operators.txt"))
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		errs = append(errs, table.ValidateOperators(rows, ops)...)
		errs = append(errs, table.ValidateMachineKinds(rows, ops)...)
	}
	if *lang == "dart" || *lang == "go" {
		ops, err := table.LoadOperators(filepath.Join(*root, "grammar", *lang, "operators.txt"))
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		errs = append(errs, table.ValidateOperators(rows, ops)...)
	}
	{
		ms, err := table.LoadMeaningDir(filepath.Join(*root, "templates", *lang, "meaning"))
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if *lang == "dart" || *lang == "go" {
			errs = append(errs, table.CheckFlowReasons(rows, ms)...)
		}
		errs = append(errs, table.CheckFlowSameAs(rows, ms)...)
		srErrs, srWarns := table.CheckStringReasons(rows, ms)
		errs = append(errs, srErrs...)
		if len(srWarns) > 0 {
			// docs/SPEC.md §4: an error under --no-todo (coverage.CheckNoTodo), a warning otherwise
			fmt.Fprintf(stderr, "check-grammar %s: warning: %d rows have flow truth but neither a string flow nor string_reason (e.g. %s)\n", *lang, len(srWarns), srWarns[0])
		}
		errs = append(errs, truth.CheckFlowFiles(*root, *lang)...)
		errs = append(errs, combos.Check(*root, *lang)...)
		if _, err := os.Stat(combos.PathOf(*root, *lang, "string")); err == nil { // the string representatives are checked once recorded
			errs = append(errs, combos.CheckOf(*root, *lang, "string")...)
		}
		if *lang == "dart" {
			errs = append(errs, checkProbeShadow(ms)...)
		}
	}
	if len(errs) > 0 {
		for _, e := range errs {
			fmt.Fprintln(stderr, e)
		}
		fmt.Fprintf(stderr, "check-grammar %s: %d problem(s)\n", *lang, len(errs))
		return 1
	}
	fmt.Fprintf(stdout, "check-grammar %s: ok (%d rows, %d kinds)\n", *lang, len(rows), len(kinds))
	return 0
}

// writeTimings writes the timings file (path, or stderr for "-") and prints the table of the slowest fixtures to stderr.
func writeTimings(path, root string, tm *truth.Timings, wall time.Duration, stderr *os.File) error {
	recs, sum := tm.Sorted(), tm.Summarize(wall)
	truth.TimingsEnv(root, &sum)
	w := io.Writer(stderr)
	if path != "-" {
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		defer f.Close()
		w = f
	}
	if err := truth.WriteTimingsJSON(w, recs, sum); err != nil {
		return err
	}
	truth.WriteTimingsTable(stderr, recs, sum, 20)
	return nil
}
