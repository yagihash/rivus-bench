// Package truth takes the ground truth of the Go fixtures by running them
// (docs/DESIGN.md §2.3, §2.4, §3). Stdlib only.
package truth

import (
	"bytes"
	"encoding/json"
)

// Canon encodes v as one canonical JSON line (§3): keys sorted at every level, no
// whitespace, no HTML escaping, "\n" at the end. Struct fields are sorted too, because
// v goes through a generic value (maps are written with sorted keys).
func Canon(v any) ([]byte, error) {
	b, err := enc(v)
	if err != nil {
		return nil, err
	}
	var g any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if err := d.Decode(&g); err != nil {
		return nil, err
	}
	return enc(g)
}

func enc(v any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
