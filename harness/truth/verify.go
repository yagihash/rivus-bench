package truth

import (
	"fmt"
	"sort"

	"github.com/yagihash/rivus-bench/harness/table"
)

// VerifyInputs recomputes the input hash of every fixture of the language and compares it with truth/<lang>/_inputs.json and the <id>.inputs files, without
// building anything. It returns one message per disagreement: a fixture whose inputs changed since its hash was recorded, a fixture
// without a hash file, a hash file of a fixture that is gone. A row that this machine does not run (`arch`) is compared only on its own
// machine (its truth, and so its hash file, is taken there), so its hash file, present or not, is not compared.
func VerifyInputs(root string, l Lang) ([]string, error) {
	if l.Inputs == nil {
		return nil, fmt.Errorf("the input hash is for -lang rust only")
	}
	byID, meaning, ids, err := loadFixtures(root, l)
	if err != nil {
		return nil, err
	}
	shared, hasher, err := l.Inputs(root)
	if err != nil {
		return nil, err
	}
	oldShared, idx, err := ReadInputs(root, l.Name)
	if err != nil {
		return nil, err
	}
	var msgs []string
	have := map[string]bool{}
	for _, id := range ids {
		have[id] = true
		row, ok := byID[id]
		if !ok {
			msgs = append(msgs, id+": fixture has no template row in the table")
			continue
		}
		if !row.OnHost() {
			continue
		}
		var mp *table.Meaning
		if m, has := meaning[id]; has {
			mp = &m
		}
		h, err := hasher(id, row, mp)
		if err != nil {
			return nil, fmt.Errorf("%s: input hash: %w", id, err)
		}
		switch rec, ok := idx[id]; {
		case oldShared != shared:
			msgs = append(msgs, id+": the shared inputs (the harness, the runtime, rustc) changed since the hash in truth/"+l.Name+"/"+InputsFile+" was recorded (take its truth: take-truth -lang "+l.Name+" -only "+id+")")
		case !ok:
			msgs = append(msgs, id+": no hash file truth/"+l.Name+"/"+id+InputsExt+" (take its truth: take-truth -lang "+l.Name+" -only "+id+")")
		case rec != h:
			msgs = append(msgs, id+": its inputs changed since the hash in truth/"+l.Name+"/"+id+InputsExt+" was recorded (take its truth: take-truth -lang "+l.Name+" -only "+id+")")
		}
	}
	for id := range idx {
		if !have[id] {
			msgs = append(msgs, id+": truth/"+l.Name+"/"+id+InputsExt+" exists for a fixture that does not exist")
		}
	}
	sort.Strings(msgs)
	return msgs, nil
}
