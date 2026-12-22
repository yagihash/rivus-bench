package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yagihash/rivus-bench/harness/codegen"
	"github.com/yagihash/rivus-bench/harness/toolver"
	"github.com/yagihash/rivus-bench/harness/truth"
)

// runGenCodegen is `harness gen-codegen -lang L [-root dir]`: it writes codegen/<lang>/fixtures from templates/<lang>/codegen. With no
// table it writes nothing.
func runGenCodegen(args []string, stderr *os.File) int {
	fs := flag.NewFlagSet("gen-codegen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lang := fs.String("lang", "", "language")
	root := fs.String("root", ".", "repository root")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *lang != "go" && *lang != "dart" && *lang != "rust" {
		fmt.Fprintln(stderr, "gen-codegen: -lang go, dart or rust is required")
		return 2
	}
	files, errs := codegen.Generate(*root, *lang)
	if len(errs) > 0 {
		fmt.Fprintf(stderr, "gen-codegen: %d problem(s):\n%s\n", len(errs), joinLines(errs))
		return 1
	}
	if err := codegen.Write(*root, *lang, files); err != nil {
		fmt.Fprintln(stderr, "gen-codegen:", err)
		return 1
	}
	return 0
}

// runCodegen is take-truth and check-grammar with -set codegen (G29): the truth of codegen/<lang>/fixtures, and the check of the tables,
// the fixtures and the committed truth. With no tree, take-truth does nothing.
func runCodegen(cmd, lang, root, only string, twice bool, stdout, stderr *os.File) int {
	if lang != "go" && lang != "dart" && lang != "rust" {
		fmt.Fprintln(stderr, cmd+": -set codegen: -lang go, dart or rust is required")
		return 2
	}
	if cmd == "check-grammar" {
		if errs := codegen.CheckTruth(root, lang); len(errs) > 0 {
			fmt.Fprintf(stderr, "%s\ncheck-grammar %s -set codegen: %d problem(s)\n", joinLines(errs), lang, len(errs))
			return 1
		}
		fmt.Fprintf(stdout, "check-grammar %s -set codegen: ok\n", lang)
		return 0
	}
	if _, err := os.Stat(codegen.Dir(root, lang)); os.IsNotExist(err) {
		return 0
	}
	toolver.Warn(stderr, lang, codegen.MetaPath(root, lang))
	globs := truth.SplitOnly(only)
	files, err := codegen.Take(root, lang, globs)
	if err == nil && twice {
		var again map[string][]byte
		if again, err = codegen.Take(root, lang, globs); err == nil {
			err = truth.Same(files, again)
		}
	}
	if err == nil {
		err = codegen.WriteTruth(root, lang, files)
	}
	if err == nil {
		var meta []byte
		if meta, err = codegen.Meta(root, lang); err == nil {
			err = writeSetMeta(stderr, lang, codegen.MetaPath(root, lang), len(globs) == 0, meta)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "take-truth "+lang+" -set codegen:", err)
		return 1
	}
	return 0
}
