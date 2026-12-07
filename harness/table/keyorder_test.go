package table

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// rustKeyOrder is the one order of the keys of a row in templates/rust/rows. The rows are written by hand: this keeps the files alike.
var rustKeyOrder = []string{"kind", "variant", "split", "source", "state", "structural", "reason", "string_reason", "template", "implicit_calls", "flow_implicit_calls", "fresh_process", "arch", "flow_reason", "flow_same_as", "order"}

func TestRustRowKeyOrder(t *testing.T) {
	files, err := filepath.Glob("../../templates/rust/rows/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no row files: %v", err)
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		dec := json.NewDecoder(bytes.NewReader(data))
		if _, err := dec.Token(); err != nil { // [
			t.Fatal(err)
		}
		for dec.More() {
			if _, err := dec.Token(); err != nil { // {
				t.Fatal(err)
			}
			last := -1
			for dec.More() {
				tok, err := dec.Token()
				if err != nil {
					t.Fatal(err)
				}
				key := tok.(string)
				i := slices.Index(rustKeyOrder, key)
				if i < 0 || i < last {
					t.Errorf("%s: key %q is unknown or out of order (order: %v)", filepath.Base(f), key, rustKeyOrder)
				}
				last = i
				var skip json.RawMessage
				if err := dec.Decode(&skip); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := dec.Token(); err != nil { // }
				t.Fatal(err)
			}
		}
	}
}
