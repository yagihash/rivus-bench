package scale

import (
	"fmt"
	"path"
	"sort"
)

func init() {
	RegisterPkgs("dart", "chain")
	RegisterPkgs("dart", "dispatch")
}

// dartFile is one unit file of a Dart program: where it is and which units [Lo, Hi) it holds.
type dartFile struct {
	Path   string
	Lo, Hi int
}

// dartLayout places the n units. With one package the files are u0000.dart, ... at the root, perFile units each. With
// pkgs > 1 the units go to the directories p0 ... p(pkgs-1), about n/pkgs each (the first n%pkgs get one more), and each directory
// is split into files of perFile units: p3/u0000.dart.
func dartLayout(n, perFile, pkgs int) []dartFile {
	var fs []dartFile
	if pkgs <= 1 {
		for f := 0; f < dartSplit(n, perFile); f++ {
			fs = append(fs, dartFile{dartUnitFile(f), f * perFile, min(n, (f+1)*perFile)})
		}
		return fs
	}
	lo := 0
	for k := 0; k < pkgs; k++ {
		size := n / pkgs
		if k < n%pkgs {
			size++
		}
		for f := 0; f < dartSplit(size, perFile); f++ {
			fs = append(fs, dartFile{fmt.Sprintf("p%d/%s", k, dartUnitFile(f)), lo + f*perFile, lo + min(size, (f+1)*perFile)})
		}
		lo += size
	}
	return fs
}

// dartFileOf is the index in the layout of the file that holds unit i, -1 for none. The files hold consecutive ranges in order, so
// it is a binary search.
func dartFileOf(fs []dartFile, i int) int {
	f := sort.Search(len(fs), func(f int) bool { return fs[f].Hi > i })
	if f < len(fs) && i >= fs[f].Lo {
		return f
	}
	return -1
}

// dartImportLine is the relative import of file `to` from file `from`.
func dartImportLine(from, to string) string {
	return fmt.Sprintf("import '%s';", pathRel(path.Dir(from), to))
}

// pathRel is the slash-separated relative path from directory base to target; both are relative to the same root.
func pathRel(base, target string) string {
	if base == "." {
		return target
	}
	up := ""
	for b := base; b != "."; b = path.Dir(b) {
		up += "../"
	}
	return up + target
}

func dartPaths(fs []dartFile) []string {
	var ps []string
	for _, f := range fs {
		ps = append(ps, f.Path)
	}
	return ps
}
