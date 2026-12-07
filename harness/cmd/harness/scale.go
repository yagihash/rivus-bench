package main

import (
	"flag"
	"fmt"
	"github.com/yagihash/rivus-bench/harness/toolver"
	"io"
	"path"
	"path/filepath"
	"strings"

	"github.com/yagihash/rivus-bench/harness/scale"
)

// runScale is gen-scale and check-scale (docs/G11-PLAN.md §2.2).
//
//	harness gen-scale -lang L -shape S -n N -out dir [-type int|string|both] [-per-file U] [-pkgs P] [-root .]
//	harness gen-scale -committed -lang L [-root .]
//	harness check-scale -lang L [-only globs] [-root .]
//	harness check-scale -dir dir
func runScale(cmd string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	lang := fs.String("lang", "", "go, dart or rust")
	root := fs.String("root", ".", "repository root")
	shape := fs.String("shape", "", "gen-scale: "+strings.Join(scale.Shapes, ", "))
	n := fs.Int("n", 0, "gen-scale: size N (3 to 100000)")
	out := fs.String("out", "", "gen-scale: output directory (empty, or one gen-scale wrote earlier)")
	typ := fs.String("type", "both", "gen-scale: int, string or both")
	perFile := fs.Int("per-file", 250, "gen-scale: units per file")
	pkgs := fs.Int("pkgs", 1, "gen-scale: packages (chain and dispatch)")
	committed := fs.Bool("committed", false, "gen-scale: write every committed perf/<lang>/ program")
	only := fs.String("only", "", "check-scale: only the committed programs whose perf path matches one of these globs (comma-separated)")
	dir := fs.String("dir", "", "check-scale: check one generated directory")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintln(stderr, cmd+":", err)
		return 1
	}
	if cmd == "check-scale" {
		if *dir != "" {
			if *lang != "" || *only != "" {
				fmt.Fprintln(stderr, "check-scale: -dir takes no -lang or -only")
				return 2
			}
			if m, err := scale.ReadMeta(*dir); err == nil {
				toolver.Warn(stderr, m.Lang, filepath.Join(*dir, "meta.json"))
			}
			if err := scale.CheckDir(*dir); err != nil {
				return fail(err)
			}
			return 0
		}
		if *lang == "" {
			fmt.Fprintln(stderr, "check-scale: -lang or -dir is required")
			return 2
		}
		if !scale.Registered(*lang) {
			return fail(fmt.Errorf("lang %s: not implemented yet", *lang))
		}
		toolver.Warn(stderr, *lang, toolver.MetaPath(*root, "perf", *lang))
		pats := strings.Split(*only, ",")
		bad := 0
		for _, t := range scale.Committed(*root) {
			if t.Opts.Lang != *lang || (*only != "" && !matchAny(pats, t.Dir)) {
				continue
			}
			if err := scale.CheckDir(filepath.Join(*root, t.Dir)); err != nil {
				fmt.Fprintf(stderr, "check-scale %s: %v\n", t.Dir, err)
				bad++
			}
		}
		if bad > 0 {
			return 1
		}
		return 0
	}
	if *committed {
		if *lang == "" || *out != "" || *shape != "" || *n != 0 {
			fmt.Fprintln(stderr, "gen-scale: -committed takes -lang (and -root) only")
			return 2
		}
		if !scale.Registered(*lang) {
			return fail(fmt.Errorf("lang %s: not implemented yet", *lang))
		}
		for _, t := range scale.Committed(*root) {
			if t.Opts.Lang != *lang {
				continue
			}
			p, err := scale.GenerateChecked(t.Opts)
			if err == nil {
				err = scale.WriteDir(filepath.Join(*root, t.Dir), p)
			}
			if err != nil {
				return fail(err)
			}
		}
		return 0
	}
	if *out == "" {
		fmt.Fprintln(stderr, "gen-scale: -out is required")
		return 2
	}
	o := scale.Options{Lang: *lang, Shape: *shape, N: *n, Types: *typ, PerFile: *perFile, Pkgs: *pkgs, Root: *root}
	if err := o.Validate(); err != nil {
		fmt.Fprintln(stderr, "gen-scale:", err)
		return 2
	}
	p, err := scale.GenerateChecked(o)
	if err == nil {
		err = scale.WriteDir(*out, p)
	}
	if err != nil {
		return fail(err)
	}
	return 0
}

func matchAny(pats []string, p string) bool {
	for _, g := range pats {
		if ok, _ := path.Match(strings.TrimSuffix(g, "/"), p); ok {
			return true
		}
	}
	return false
}
