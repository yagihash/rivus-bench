package gotake

import (
	"strings"
	"testing"
)

// The probes of a file resolve the types of the program's other packages, by the import paths of the repository's module.
func TestProbeRangesOverTypesOfAnotherPackage(t *testing.T) {
	srcs := map[string][]byte{
		"entry.go":   []byte("package main\n\nimport \"github.com/yagihash/rivus-bench/programs/go/p/seq\"\n\nfunc f() {\n\tfor range seq.All() {\n\t}\n}\n"),
		"seq/seq.go": []byte("package seq\n\nimport \"iter\"\n\nfunc All() iter.Seq[int] {\n\treturn nil\n}\n"),
	}
	out, err := probe(modulePackages("p", srcs), "entry.go", srcs)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `rt.PB("entry.go:6:2 range-body")`) {
		t.Errorf("the body of the iterator has no probe:\n%s", out)
	}
}
