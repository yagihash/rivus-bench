package table

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// CheckExperiments compiles, for each flag that an n/a row is marked with, harness/experiments/<lang>/<flag>.dart
// with the plain toolchain: it has to fail (the syntax is still behind the experiment). It also compiles it with
// --enable-experiment=<flag>, which has to pass, so that a broken sample cannot make the check pass for good.
func CheckExperiments(root, lang string, rows []Row) []string {
	var errs []string
	tmp, err := os.MkdirTemp("", "experiments")
	if err != nil {
		return []string{err.Error()}
	}
	defer os.RemoveAll(tmp)
	for _, flag := range Experiments(rows) {
		src := filepath.Join(root, "harness", "experiments", lang, flag+".dart")
		if _, err := os.Stat(src); err != nil {
			errs = append(errs, fmt.Sprintf("experiment %s: no sample program: %v", flag, err))
			continue
		}
		out := filepath.Join(tmp, flag+".dill")
		if o, err := exec.Command("dart", "compile", "kernel", "--enable-experiment="+flag, src, "-o", out).CombinedOutput(); err != nil {
			errs = append(errs, fmt.Sprintf("experiment %s: the sample does not compile with the experiment enabled: %v\n%s", flag, err, o))
			continue
		}
		if o, err := exec.Command("dart", "compile", "kernel", src, "-o", out).CombinedOutput(); err == nil {
			errs = append(errs, fmt.Sprintf("experiment %s is now part of the language: write templates for these rows", flag))
		} else if _, isExit := err.(*exec.ExitError); !isExit {
			errs = append(errs, fmt.Sprintf("experiment %s: cannot run dart: %v\n%s", flag, err, o))
		}
	}
	return errs
}
