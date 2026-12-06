package scale

import (
	"fmt"
	"strings"
)

func init() {
	RegisterPkgs("rust", "chain")
	RegisterPkgs("rust", "dispatch")
}

// rustPart is one unit file of a Rust program: the units lo..hi-1 live in it. With -pkgs 1 the files are u0000.rs ... at the crate
// root; with -pkgs P the units are cut into P modules p0 ... p(P-1) (PLAN §1.10) whose files are p<k>/u0000.rs ..., each module
// declared by p<k>/mod.rs and the crate's main.rs.
type rustPart struct {
	Pkg    int // -1 when the program is not split
	Name   string
	Mod    string // the path of the module, as written in a call: crate::u0000 or crate::p1::u0000
	Lo, Hi int
}

// rustParts cuts n units into the unit files of pkgs packages: the packages hold n/pkgs units each (the first n%pkgs one more), and
// each package is split into files of perFile units.
func rustParts(n, perFile, pkgs int) []rustPart {
	if pkgs <= 1 {
		var ps []rustPart
		for f := 0; f < rustFiles(n, perFile); f++ {
			ps = append(ps, rustPart{-1, rustFile(f), "crate::" + rustMod(f), f * perFile, min(n, (f+1)*perFile)})
		}
		return ps
	}
	var ps []rustPart
	lo := 0
	for k := 0; k < pkgs; k++ {
		size := n / pkgs
		if k < n%pkgs {
			size++
		}
		for f := 0; f < rustFiles(size, perFile); f++ {
			ps = append(ps, rustPart{k, fmt.Sprintf("p%d/%s", k, rustFile(f)), fmt.Sprintf("crate::p%d::%s", k, rustMod(f)),
				lo + f*perFile, lo + min(size, (f+1)*perFile)})
		}
		lo += size
	}
	return ps
}

// rustPartOf is the index in ps of the file that holds unit i.
func rustPartOf(ps []rustPart, i int) int {
	for f, p := range ps {
		if i >= p.Lo && i < p.Hi {
			return f
		}
	}
	panic(fmt.Sprintf("unit %d is in no file", i))
}

// rustSupportParts is rustSupport for a layout: main.rs declares the modules (and `extra`, such as api), and a split program also
// has the p<k>/mod.rs files.
func rustSupportParts(ps []rustPart, extra ...string) []Source {
	var top []string
	mods := map[int][]string{}
	for _, p := range ps {
		if p.Pkg < 0 {
			top = append(top, strings.TrimSuffix(p.Name, ".rs"))
			continue
		}
		if len(mods[p.Pkg]) == 0 {
			top = append(top, fmt.Sprintf("p%d", p.Pkg))
		}
		mods[p.Pkg] = append(mods[p.Pkg], strings.TrimSuffix(p.Name[strings.Index(p.Name, "/")+1:], ".rs"))
	}
	srcs := rustSupportMods(append(extra, top...))
	for k := 0; k < len(top); k++ {
		var b strings.Builder
		for _, m := range mods[k] {
			fmt.Fprintf(&b, "pub mod %s;\n", m)
		}
		if b.Len() > 0 {
			srcs = append(srcs, Source{fmt.Sprintf("p%d/mod.rs", k), []byte(b.String())})
		}
	}
	return srcs
}
