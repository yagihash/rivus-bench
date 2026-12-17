package combos

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
	"github.com/yagihash/rivus-bench/harness/table"
)

// The Rust generator of the xmod context (G17, docs/SPEC.md §8): combos/rust/xmod/fixtures/<id>/ is a cargo workspace of two member
// crates, the app (the fixture) and the lib (the callee):
//
//	Cargo.toml          [workspace] members = ["app", "lib"], [workspace.dependencies] (the lib and the runtime, as paths), [profile.dev]
//	app/Cargo.toml      the package <id>: `xmod_lib = { workspace = true }`, the runtime the same way
//	app/{fixture.rs,main.rs}
//	lib/Cargo.toml      the package xmod_lib
//	lib/src/lib.rs      the callee, in the context's template after `<<file:lib/src/lib.rs>>`
//	combo.json          the variants; every site and callee path is below <id>, so it begins with app/ or lib/
//
// Only the E and C representatives get the context: the I ones are `todo` cells (todo.json, with the reason of xmodTodo). Like the files of
// the base set, the manifests name the runtime as the take sees it (the copy of the fixture stands in fixtures/rust/<id>).

// xmodApp (xmod.go) is the directory of the fixture's crate, the prefix of its paths in combo.json.

// xmodLib is the file of the callee's crate that the template names.
const xmodLib = "lib/src/lib.rs"

// xmodTodo is the reason of the `todo` cell of a fixture that has no E representative (only I, and the control).
const xmodTodo = "G17 covers E and C reps only for Rust (the user, 2026-12-09)"

// xmodRustDir is the xmod set: combos/rust/xmod/fixtures from templates/rust/combos/xmod. The cells that are n/a or todo for `pkg` are the
// same for xmod (it does not widen the representatives).
func xmodRustDir(root string) (rustDir, error) {
	d, err := argRustDir(root)
	if err != nil {
		return rustDir{}, err
	}
	d.xmod, d.ctxs, d.out, d.moduleOf = true, []string{"xmod"}, filepath.Join("combos", "rust", "xmod", "fixtures"), map[string]string{}
	for _, c := range XmodPickedContexts("rust") {
		if _, err := os.Stat(filepath.Join(root, "templates", "rust", "combos", "xmod", c+".tmpl")); err == nil {
			d.ctxs = append(d.ctxs, c)
		}
	}
	if d.xpick, err = XmodFixtures(root, "rust"); err != nil {
		return rustDir{}, err
	}
	d.load = func(root, lang, ctx string) (*Template, error) {
		return loadTemplate(filepath.Join(root, "templates", lang, "combos", "xmod", ctx+".tmpl"), ctx)
	}
	for _, m := range []map[string]string{d.na, d.todo} {
		for k, v := range m {
			if id, ok := strings.CutSuffix(k, "@pkg"); ok {
				for _, c := range append([]string{"xmod"}, XmodPickedContexts("rust")...) {
					m[id+"@"+c] = v
				}
			}
		}
	}
	xt, err := readReasons(root, "rust", filepath.Join("xmod", "todo"))
	if err != nil {
		return rustDir{}, err
	}
	for k, v := range xt {
		d.todo[k] = v
	}
	reps, err := readAllReps(root, "rust")
	if err != nil {
		return rustDir{}, err
	}
	for id, r := range reps { // a fixture with no E representative is a todo cell, and says so in todo.json
		if ir, ok := r[table.TypeInt]; ok && ir.E == "" && d.todo[id] == "" && d.todo[id+"@xmod"] == "" && d.na[id+"@pkg"] == "" {
			return rustDir{}, fmt.Errorf("templates/rust/combos/xmod/todo.json: %s has no E representative: add it with the reason %q", id, xmodTodo)
		}
	}
	return d, nil
}

// GenerateRustXmod writes combos/rust/xmod/fixtures. It does nothing while there is no template under templates/rust/combos/xmod.
func GenerateRustXmod(root string) error {
	if _, err := loadTemplate(filepath.Join(root, "templates", "rust", "combos", "xmod", "xmod.tmpl"), "xmod"); err != nil {
		return nil
	}
	d, err := xmodRustDir(root)
	if err != nil {
		return err
	}
	return generateRustFixtures(root, d)
}

// xmodRustLayout puts the files of rustFixtureFiles in the workspace: the fixture and the driver in app/, the callee's file as the
// template named it, the manifests, and combo.json at the root. The probes of fixture.rs name their file app/fixture.rs.
func xmodRustLayout(id string, in map[string][]byte) (map[string][]byte, error) {
	out := map[string][]byte{"Cargo.toml": []byte(xmodRootCargo), "app/Cargo.toml": []byte(xmodAppCargo(id)), "lib/Cargo.toml": []byte(xmodLibCargo), "combo.json": in["combo.json"]}
	out["app/fixture.rs"] = RenameProbeFile(in["fixture.rs"], xmodApp+"fixture.rs")
	// the driver stands one directory deeper than in the base set: the runtime is the crate, so its `mod rt;` is replaced by the take,
	// but the path in the committed text is the one of the layout
	out["app/main.rs"] = []byte(strings.Replace(string(in["main.rs"]), `"../../../harness/`, `"../../../../harness/`, 1))
	for name, b := range in {
		switch name {
		case "combo.json", "fixture.rs", "main.rs", "Cargo.toml", "ext/Cargo.toml":
		default:
			if name != xmodLib {
				return nil, fmt.Errorf("the template wrote %s: the callee's file is %s", name, xmodLib)
			}
			out[name] = b
		}
	}
	if out[xmodLib] == nil {
		return nil, fmt.Errorf("the template of xmod has no `<<file:%s>>` part", xmodLib)
	}
	return out, nil
}

const xmodManifestHead = "# Code generated by harness generate; DO NOT EDIT.\n"

// xmodRootCargo is the manifest of the workspace. The path of the runtime is the one of the take's layout (fixtures/rust/<id>).
var xmodRootCargo = xmodManifestHead + `[workspace]
members = ["app", "lib"]
resolver = "3"

[workspace.dependencies]
xmod_lib = { path = "lib" }
rivus-bench-rt = { path = "../../../harness/rt/rust" }

` + rustProfileDev()

// rustProfileDev is the [profile.dev] section of harness/gen's manifest (the profile the call probe needs), cut from what gen.CargoToml writes,
// so that the workspace of xmod has the one text.
func rustProfileDev() string {
	return cutSection(string(gen.CargoToml("generate", "x", nil)), "[profile.dev]")
}

// cutSection is the section of manifest m that starts at header, up to the next `[` header (or the end).
func cutSection(m, header string) string {
	i := strings.Index(m, header)
	if i < 0 {
		panic("the manifest has no " + header)
	}
	m = m[i:]
	if j := strings.Index(m[1:], "\n["); j >= 0 {
		m = m[:j+2]
	}
	return m
}

func xmodAppCargo(id string) string {
	return xmodManifestHead + `[package]
name = "` + id + `"
version = "0.0.0"
edition = "` + gen.RustEdition + `"
publish = false

[[bin]]
name = "` + id + `"
path = "main.rs"

[dependencies]
xmod_lib = { workspace = true }
rivus-bench-rt = { workspace = true }
`
}

const xmodLibCargo = xmodManifestHead + `[package]
name = "xmod_lib"
version = "0.0.0"
edition = "` + gen.RustEdition + `"
publish = false

[lib]
path = "src/lib.rs"

[dependencies]
rivus-bench-rt = { workspace = true }
`
