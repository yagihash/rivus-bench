package table

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Flow is one value flow of a row: the source goes into slot From and reaches the sink at slot To.
type Flow struct {
	ID       string `json:"id"`
	From     string `json:"from"`
	To       string `json:"to"`
	Via      string `json:"via"`
	Implicit bool   `json:"implicit"`
}

// Meaning is the entry of one row in templates/<lang>/meaning.json (docs/DESIGN.md §4).
// Body is the code of the variant functions, with {SLOT} placeholders. A slot of a variant
// becomes source() (the From slot), sink (the To slot) or 0 (the others). Control is a slot
// that no flow reads: the generator puts the source there for the row's control variant.
type Meaning struct {
	Row     string   `json:"row"` // Kind#Variant, as Row.ID
	Slots   []string `json:"slots"`
	Control string   `json:"control"`
	Body    []string `json:"body"`
	Flows   []Flow   `json:"flows"`
}

// FuncName is the name of the variant function of a flow id.
func FuncName(id string) string { return "flow_" + strings.ReplaceAll(id, "-", "_") }

// CtrlName is the name of the row's control function.
const CtrlName = "ctrl_1"

// CtrlID is the id of the row's control in the truth.
const CtrlID = "ctrl-1"

// LoadMeaning reads a meaning table and validates it against its own slots. A missing
// file is an empty table.
func LoadMeaning(path string) ([]Meaning, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var ms []Meaning
	if err := dec.Decode(&ms); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	rows, funcs := map[string]bool{}, map[string]bool{CtrlName: true}
	for _, m := range ms {
		slot := map[string]bool{}
		for _, s := range m.Slots {
			slot[s] = true
		}
		if rows[m.Row] || len(m.Body) == 0 || !slot["SINK"] || !slot[m.Control] {
			return nil, fmt.Errorf("%s: %s: duplicate row, no body, no SINK slot or unknown control slot", path, m.Row)
		}
		rows[m.Row] = true
		for _, f := range m.Flows {
			fn := FuncName(f.ID)
			if funcs[fn] || !slot[f.From] || f.To != "SINK" || f.From == m.Control || f.Via == "" {
				return nil, fmt.Errorf("%s: %s: bad flow %q (duplicate id, unknown slot, a flow from the control slot, or no via)", path, m.Row, f.ID)
			}
			funcs[fn] = true
		}
	}
	return ms, nil
}
