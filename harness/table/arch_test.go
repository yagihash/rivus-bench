package table

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestArchField(t *testing.T) {
	r := func(arch, state string) Row {
		return Row{Kind: "A", Variant: "-", Split: "hand", Source: "grammar", State: state, Template: "a.tmpl", Arch: arch}
	}
	if errs := Validate([]Row{r("x86_64", "template")}, []string{"A"}); len(errs) != 0 {
		t.Errorf("x86_64 on a template row: %v", errs)
	}
	for _, bad := range []Row{r("riscv", "template"), r("x86_64", "todo")} {
		if errs := Validate([]Row{bad}, []string{"A"}); len(errs) == 0 {
			t.Errorf("arch %q on a %s row is not reported", bad.Arch, bad.State)
		}
	}
}

func TestOnHost(t *testing.T) {
	if !(Row{}).OnHost() {
		t.Error("a row without arch is for every machine")
	}
	if got, want := (Row{Arch: HostArch()}).OnHost(), true; got != want {
		t.Errorf("arch of the host: %v", got)
	}
	if (Row{Arch: "none"}).OnHost() {
		t.Error("another machine is not the host")
	}
	if runtime.GOARCH == "amd64" && HostArch() != "x86_64" {
		t.Errorf("HostArch = %s", HostArch())
	}
}

func TestValidateArch(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "templates", "rust")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, src string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("asm.tmpl", "#[cfg(target_arch = \"x86_64\")]\nfn f() {}\n")
	write("plain.tmpl", "fn f() {}\n")
	row := func(id, tmpl, arch string) Row { return Row{Kind: id, Variant: "-", Template: tmpl, Arch: arch} }
	rows := []Row{
		row("ok", "asm.tmpl", "x86_64"),
		row("plain", "plain.tmpl", ""),
		row("no-mark", "asm.tmpl", ""),
		row("no-cfg", "plain.tmpl", "x86_64"),
	}
	got := ValidateArch(root, "rust", rows)
	want := []string{
		`no-mark: its template has a target_arch cfg, so the row needs arch (docs/SPEC.md §7)`,
		`no-cfg: has arch x86_64 but its template has no #[cfg(target_arch = "x86_64")]`,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
