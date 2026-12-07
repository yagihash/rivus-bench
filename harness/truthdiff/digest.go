package truthdiff

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Digests is the SHA-256 of each kind of truth of a tree (docs/G12-PLAN.md §4):
// of its rows sorted, each as the position-free identity (the shape when the
// kind has one, else the key) and every field but the position fields. The
// digest does not change when only positions move. A kind the tree cannot be
// read for has an empty digest.
func Digests(t Tree, names []string) (map[string]string, error) {
	if len(names) == 0 {
		names = Kinds()
	}
	out := map[string]string{}
	for _, name := range names {
		k, ok := kinds[name]
		if !ok {
			return nil, fmt.Errorf("unknown kind %q", name)
		}
		rows, err := k.Read(t)
		var w *WarnError
		if errors.As(err, &w) {
			out[name] = ""
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if k.Optional && len(rows) == 0 {
			continue // as before G13: no digest of a kind with no rows
		}
		pos := set(k.PositionFields)
		lines := make([]string, 0, len(rows))
		for _, r := range rows {
			id := r.Shape
			if id == "" {
				id = r.Key
			}
			f := map[string]any{}
			for n, v := range r.Fields {
				if !pos[n] {
					f[n] = v
				}
			}
			b, err := json.Marshal(f) // map keys are sorted
			if err != nil {
				return nil, err
			}
			lines = append(lines, r.Lang+"\x00"+r.Fixture+"\x00"+id+"\x00"+string(b))
		}
		sort.Strings(lines)
		sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
		out[name] = hex.EncodeToString(sum[:])
	}
	return out, nil
}

// WriteDigests prints the digests of a ref as a Markdown table, or as JSON.
func WriteDigests(w io.Writer, ref string, d map[string]string, asJSON bool) error {
	names := make([]string, 0, len(d))
	for n := range d {
		names = append(names, n)
	}
	sort.Strings(names)
	if asJSON {
		b, err := json.MarshalIndent(struct {
			Schema  int               `json:"schema"`
			Ref     string            `json:"ref"`
			Digests map[string]string `json:"digests"`
		}{SchemaVersion, ref, d}, "", "  ")
		if err != nil {
			return err
		}
		_, err = w.Write(append(b, '\n'))
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Digests of %s:\n\n| kind | sha256 |\n|---|---|\n", ref)
	for _, n := range names {
		fmt.Fprintf(&b, "| %s | %s |\n", n, d[n])
	}
	_, err := io.WriteString(w, b.String())
	return err
}
