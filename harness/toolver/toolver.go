// Package toolver compares the local toolchain with the one the committed truth was taken with (_meta.json), so take-truth and
// check-scale can warn when they differ. The committed truth is taken with CI's toolchain, which is authoritative.
package toolver

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// pins says where CI's version of each language comes from.
var pins = map[string]string{
	"go":   "the `toolchain` line of go.mod",
	"dart": "the `sdk:` pin in .github/workflows/ci.yml (renovate bumps it)",
	"rust": "rust-toolchain.toml",
}

var dartVerRe = regexp.MustCompile(`Dart SDK version: (\d+\.\d+\.\d+\S*) \((\w+)\)`)

// Local is the version of the toolchain on PATH, written the way `toolchain` of a _meta.json is.
func Local(lang string) (string, error) {
	switch lang {
	case "go":
		out, err := exec.Command("go", "env", "GOVERSION").Output()
		return strings.TrimSpace(string(out)), err
	case "dart":
		out, err := exec.Command("dart", "--version").CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("dart --version: %w", err)
		}
		m := dartVerRe.FindSubmatch(out)
		if m == nil {
			return "", fmt.Errorf("cannot read the version from %q", out)
		}
		return string(m[1]) + " (" + string(m[2]) + ")", nil
	case "rust":
		out, err := exec.Command("rustc", "--version").Output()
		return strings.TrimPrefix(strings.TrimSpace(string(out)), "rustc "), err
	}
	return "", fmt.Errorf("unknown language %q", lang)
}

// Committed is the `toolchain` of a _meta.json or meta.json file.
func Committed(metaPath string) (string, error) {
	b, err := os.ReadFile(metaPath)
	if err != nil {
		return "", err
	}
	var m struct {
		Toolchain string `json:"toolchain"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return "", fmt.Errorf("%s: %w", metaPath, err)
	}
	return m.Toolchain, nil
}

// Message is the warning for a local version that differs from the committed one, or "" when they are the same.
func Message(lang, local, committed string) string {
	if local == committed {
		return ""
	}
	return fmt.Sprintf("warning: local %s toolchain is %q, but the committed truth was taken with %q; the truth taken here may differ from CI's, and CI's version (%s) is authoritative",
		lang, local, committed, pins[lang])
}

// Warn writes the warning for lang to w when the local toolchain differs from the toolchain in metaPath. A toolchain that cannot
// be read is not a warning here: the command that needs it fails with its own message.
func Warn(w io.Writer, lang, metaPath string) {
	warn(w, lang, metaPath, Local)
}

func warn(w io.Writer, lang, metaPath string, local func(string) (string, error)) {
	committed, err := Committed(metaPath)
	if err != nil || committed == "" {
		return
	}
	l, err := local(lang)
	if err != nil {
		return
	}
	if m := Message(lang, l, committed); m != "" {
		fmt.Fprintln(w, m)
	}
}

// MetaPath is the committed record of the toolchain: set is "combos" for the combos tree's record; any other value (the base set, "perf", "") uses the base truth's.
func MetaPath(root, set, lang string) string {
	if set != "combos" {
		set = "truth"
	}
	return filepath.Join(root, set, lang, "_meta.json")
}
