package main

import (
	"flag"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"strings"

	"github.com/yagihash/rivus-bench/harness/scale"
	"github.com/yagihash/rivus-bench/harness/toolver"
)

// runScale is gen-scale and check-scale.
//
//	harness gen-scale -lang L -shape S -n N -out dir [-type int|string|both] [-per-file U] [-pkgs P] [-api M] [-fields F] [-nest D] [-hops H] [-rebuild R] [-filled K] [-levels L] [-depth D] [-closures C] [-calls K] [-places P] [-per-func Q] [-wrap-arg lane|wide] [-rewrap R] [-place app|dep] [-siblings W] [-throw yes|no] [-hooks H] [-preds Q] [-captures M] [-kinds K] [-switch S] [-mixed M] [-impls I] [-root .]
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
	api := fs.Int("api", 0, "gen-scale: API functions the application calls (bigdep; 0 is the default, max(2, min(24, N/2)))")
	knobs := map[string]*int{} // the size flags of scale.Knobs, set only when given
	for _, k := range scale.Knobs {
		knobs[k.Flag] = fs.Int(k.Flag, 0, "gen-scale: "+k.Help()) // 0: Help says the default, and only a given value is used
	}
	wrapArg := fs.String("wrap-arg", "", "gen-scale: wrap, what the request is: lane (the default) or wide (then the knobs of wide apply)")
	place := fs.String("place", "", "gen-scale: -shape adapters, unwind, tables or funnel, where the library stands: app (the default) or dep, a dependency")
	throw := fs.String("throw", "", "gen-scale: -shape unwind, whether the deepest element throws: yes (the default) or no")
	committed := fs.Bool("committed", false, "gen-scale: write every committed perf/<lang>/ program")
	only := fs.String("only", "", "check-scale: only the committed programs whose perf path matches one of these globs (comma-separated)")
	dir := fs.String("dir", "", "check-scale: check one generated directory")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	given := scale.KnobSet{}
	fs.Visit(func(f *flag.Flag) {
		if v, ok := knobs[f.Name]; ok {
			given[f.Name] = *v
		}
	})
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
		var pats []string
		if *only != "" {
			var err error
			if pats, err = parseGlobs(*only); err != nil {
				fmt.Fprintln(stderr, "check-scale: -only:", err)
				return 2
			}
		}
		bad, matched := 0, 0
		for _, t := range scale.Committed(*root) {
			if t.Opts.Lang != *lang || (pats != nil && !matchAny(pats, t.Dir)) {
				continue
			}
			matched++
			if err := scale.CheckDir(filepath.Join(*root, t.Dir)); err != nil {
				fmt.Fprintf(stderr, "check-scale %s: %v\n", t.Dir, err)
				bad++
			}
		}
		if matched == 0 {
			fmt.Fprintf(stderr, "check-scale: -only %q matches no committed %s program (a glob is matched against the whole path, for example perf/%s/nest/*)\n", *only, *lang, *lang)
			return 1
		}
		if bad > 0 {
			return 1
		}
		return 0
	}
	if *committed {
		if *lang == "" || *out != "" || *shape != "" || *n != 0 || len(given) > 0 || *wrapArg != "" || *place != "" || *throw != "" {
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
		gone, err := scale.PruneCommitted(*root, *lang)
		for _, d := range gone {
			fmt.Fprintln(stderr, "gen-scale: removed", d, "(no longer committed)")
		}
		if err != nil {
			return fail(err)
		}
		return 0
	}
	if *out == "" {
		fmt.Fprintln(stderr, "gen-scale: -out is required")
		return 2
	}
	o := scale.Options{Lang: *lang, Shape: *shape, N: *n, Types: *typ, PerFile: *perFile, Pkgs: *pkgs, API: *api, Knobs: given, WrapArg: *wrapArg, Place: *place, Throw: *throw, Root: *root}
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

// parseGlobs splits the comma-separated -only globs and refuses a malformed or empty one.
func parseGlobs(list string) ([]string, error) {
	var pats []string
	for _, g := range strings.Split(list, ",") {
		g = strings.TrimSuffix(g, "/")
		if g == "" {
			return nil, fmt.Errorf("an empty glob in %q", list)
		}
		if _, err := path.Match(g, ""); err != nil {
			return nil, fmt.Errorf("glob %q: %v", g, err)
		}
		pats = append(pats, g)
	}
	return pats, nil
}

// matchAny says whether one of the globs (checked by parseGlobs) matches p.
func matchAny(pats []string, p string) bool {
	for _, g := range pats {
		if ok, _ := path.Match(g, p); ok {
			return true
		}
	}
	return false
}
