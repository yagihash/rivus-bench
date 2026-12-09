package truth

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/yagihash/rivus-bench/harness/gen"
)

// G17, Dart: a fixture of combos/dart/xmod/fixtures/<id> is two packages, app/ (fixture.dart, main.dart) and lib/ (xmod_lib, whose files
// are below lib/lib/). The pubspecs are what a user would run `dart pub get` on; the take needs no pub get: it writes the
// package_config.json that such a run would write (app, xmod_lib and the runtime package), in a temporary copy of the two packages.
// A frame in package:xmod_lib/<f> is the file lib/lib/<f> of the fixture (the driver's `packageRoots`), so the sites and callees of
// the rows are paths below <id>.

// dartXmodExtras lists the .dart files of an xmod fixture besides app/fixture.dart and the driver app/main.dart, as paths below <id>.
func dartXmodExtras(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if rel, e := filepath.Rel(dir, p); err == nil && e == nil && !d.IsDir() && strings.HasSuffix(rel, ".dart") && rel != "app/fixture.dart" && rel != "app/main.dart" {
			out = append(out, filepath.ToSlash(rel))
		}
		return err
	})
	return out, err
}

// dartXmodBuild compiles the fixture: the committed driver, the wrapped app/fixture.dart (wrapped) and the wrapped other files (extra,
// by path below <id>) stand in <tmp>/<id>.xmod/<id>, with the package config of the three packages.
func dartXmodBuild(root, id, tmp string, wrapped []byte, extra map[string][]byte) (string, error) {
	fx := filepath.Join(tmp, id+".xmod", id)
	main, err := os.ReadFile(filepath.Join(root, "combos", "dart", "xmod", "fixtures", id, "app", "main.dart"))
	if err != nil {
		return "", err
	}
	files := map[string][]byte{"app/main.dart": main, "app/fixture.dart": wrapped}
	for rel, b := range extra {
		files[rel] = b
	}
	for rel, b := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(fx, rel)), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(fx, rel), b, 0o644); err != nil {
			return "", err
		}
	}
	abs, err := filepath.Abs(filepath.Join(root, "harness", "rt", "dart"))
	if err != nil {
		return "", err
	}
	lv := strings.Join(strings.SplitN(strings.TrimPrefix(gen.DartSDK, "^"), ".", 3)[:2], ".")
	pkg := func(name, rootURI string) string {
		return fmt.Sprintf(`{"name":%q,"rootUri":%q,"packageUri":"lib/","languageVersion":%q}`, name, rootURI, lv)
	}
	// the URIs of a package config are relative to the file's directory (app/.dart_tool)
	cfg := `{"configVersion":2,"packages":[` + strings.Join([]string{
		pkg("xmod_app", "../"), pkg("xmod_lib", "../../lib"),
		pkg("rivus_bench_rt", (&url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}).String()), // escaped: a path with a space stays a URI
	}, ",") + `]}`
	if err := os.MkdirAll(filepath.Join(fx, "app", ".dart_tool"), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(fx, "app", ".dart_tool", "package_config.json"), []byte(cfg), 0o644); err != nil {
		return "", err
	}
	return dartCompile(filepath.Join(tmp, id+".dill"), filepath.Join(fx, "app", "main.dart"))
}
