package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/yagihash/rivus-bench/harness/combos"
)

// runGenCombos is `harness gen-combos -lang L [-root dir]`: it writes combos/<lang>/reps.json (docs/G13-PLAN.md §1.2).
// With context templates (Go so far) it also writes combos/<lang>/fixtures.
func runGenCombos(args []string, stderr *os.File) int {
	fs := flag.NewFlagSet("gen-combos", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lang := fs.String("lang", "", "language")
	root := fs.String("root", ".", "repository root")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *lang != "go" && *lang != "dart" && *lang != "rust" {
		fmt.Fprintln(stderr, "gen-combos: -lang go, dart or rust is required")
		return 2
	}
	if err := combos.Write(*root, *lang); err != nil {
		fmt.Fprintln(stderr, "gen-combos:", err)
		return 1
	}
	if err := combos.GenerateFixtures(*root, *lang); err != nil {
		fmt.Fprintln(stderr, "gen-combos:", err)
		return 1
	}
	return 0
}
