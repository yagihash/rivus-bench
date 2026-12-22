package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/yagihash/rivus-bench/harness/toolver"
)

// writeSetMeta writes the _meta.json of a set (axes, codegen) at path after its takes have passed; meta is the new content. A take of the
// whole set (all) always writes it. A take with -only does not take the other fixtures, so it writes the file (the variant list) only when
// the toolchain stays true for them: the toolchain of the committed file is the one in use and the one that meta records. Otherwise it
// leaves the file as it is, says so on stderr and does not fail.
func writeSetMeta(stderr io.Writer, lang, path string, all bool, meta []byte) error {
	if !all {
		var m struct {
			Toolchain string `json:"toolchain"`
		}
		if err := json.Unmarshal(meta, &m); err != nil {
			return err
		}
		committed, err := toolver.Committed(path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		local, err := toolver.Local(lang)
		if err != nil {
			return err
		}
		if committed != local || committed != m.Toolchain {
			fmt.Fprintf(stderr, "%s is left as it is: its toolchain is %q, the one in use is %q and the base truth's is %q; take the whole set to update it\n",
				path, committed, local, m.Toolchain)
			return nil
		}
	}
	return os.WriteFile(path, meta, 0o644)
}
