package table

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// HostArch is the machine the harness runs on in the names of `arch` (the Rust target_arch).
func HostArch() string {
	switch runtime.GOARCH {
	case "amd64":
		return "x86_64"
	case "arm64":
		return "aarch64"
	}
	return runtime.GOARCH
}

// OnHost reports whether the truth of the row is taken on this machine.
func (r Row) OnHost() bool { return r.Arch == "" || r.Arch == HostArch() }

// archCfg is what a template writes for a block that is for one machine.
const archCfg = `#[cfg(target_arch = "`

// ValidateArch checks that `arch` and the templates agree (Rust): a row with an `arch` has a template that uses
// `#[cfg(target_arch = "<arch>")]`, and a template that uses a target_arch cfg belongs to a row with the `arch`.
func ValidateArch(root, lang string, rows []Row) []string {
	var errs []string
	for _, r := range rows {
		if r.Template == "" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, "templates", lang, r.Template))
		if err != nil {
			continue // a missing template is reported by generate
		}
		src := string(data)
		has := strings.Contains(src, archCfg+r.Arch+`")]`)
		switch {
		case r.Arch != "" && !has:
			errs = append(errs, r.ID()+": has arch "+r.Arch+" but its template has no "+archCfg+r.Arch+`")]`)
		case r.Arch == "" && strings.Contains(src, archCfg):
			errs = append(errs, r.ID()+": its template has a target_arch cfg, so the row needs arch (docs/SPEC.md §7)")
		}
	}
	return errs
}
