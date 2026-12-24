package scale

import (
	"slices"
	"strings"

	"github.com/yagihash/rivus-bench/harness/dirhash"
)

// goCacheDir is the module cache of a Go program whose library is a dependency in one (a placed shape with -place dep): what GOMODCACHE
// names to build it. It holds the module, unpacked, and the download files that go checks against go.sum; there is no zip, which a
// build does not read.
const goCacheDir = "modcache"

// goCached makes version v1.0.0 of the module path, with the files lib (without go.mod), in a module cache below goCacheDir. root
// is the go.mod of the application; it gets the require line. goCached returns the files of the program that the dependency adds:
// go.sum and the cache.
func goCached(root Source, path string, lib []Source) (mod Source, files []Source, err error) {
	const version = "v1.0.0"
	gomod := []byte(strings.Replace(string(root.Text), "scalebench", path, 1))
	text := map[string][]byte{path + "@" + version + "/go.mod": gomod}
	for _, s := range lib {
		text[path+"@"+version+"/"+s.Name] = s.Text
	}
	var names []string
	for n := range text {
		names = append(names, n)
	}
	slices.Sort(names) // the order that H1 takes
	zip, err := dirhash.H1(names, func(n string) ([]byte, error) { return text[n], nil })
	if err != nil {
		return Source{}, nil, err
	}
	modSum, err := dirhash.H1([]string{"go.mod"}, func(string) ([]byte, error) { return gomod, nil })
	if err != nil {
		return Source{}, nil, err
	}
	for _, s := range lib {
		files = append(files, Source{goCacheDir + "/" + path + "@" + version + "/" + s.Name, s.Text})
	}
	download := goCacheDir + "/cache/download/" + path + "/@v/" + version
	files = append(files,
		Source{goCacheDir + "/" + path + "@" + version + "/go.mod", gomod},
		Source{download + ".info", []byte(`{"Version":"` + version + `","Time":"2026-01-01T00:00:00Z"}`)},
		Source{download + ".mod", gomod},
		Source{download + ".ziphash", []byte(zip)},
		Source{"go.sum", []byte(path + " " + version + " " + zip + "\n" + path + " " + version + "/go.mod " + modSum + "\n")})
	root.Text = append(root.Text, "\nrequire "+path+" "+version+"\n"...)
	return root, files, nil
}
