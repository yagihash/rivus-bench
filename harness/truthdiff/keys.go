package truthdiff

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// KeyChange is one entry of release/key-changes.json: a removal of keys that
// was intended because the meaning of the rows changed.
// A missing ID means the whole fixture.
type KeyChange struct {
	Kind    string `json:"kind"`
	Lang    string `json:"lang"`
	Fixture string `json:"fixture"`
	ID      string `json:"id,omitempty"`
	PR      int    `json:"pr"`
	Reason  string `json:"reason"`
}

// LoadKeyChanges reads the allow list.
func LoadKeyChanges(path string) ([]KeyChange, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var l []KeyChange
	if err := json.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	for _, e := range l {
		if e.Kind == "" || e.Lang == "" || e.Fixture == "" || e.Reason == "" {
			return nil, fmt.Errorf("%s: entry needs kind, lang, fixture and reason: %+v", path, e)
		}
	}
	return l, nil
}

func (e KeyChange) covers(c Change) bool {
	combo := strings.HasPrefix(c.Kind, "combo-") && (c.Kind == "combo-"+e.Kind || c.Kind == "combo-ret-"+e.Kind || c.Kind == "combo-xmod-"+e.Kind || c.Kind == "combo-async-"+e.Kind || c.Kind == "combo-dyn-"+e.Kind || c.Kind == "combo-nest-"+e.Kind || c.Kind == "combo-try-"+e.Kind) // an entry of a base fixture covers its combos
	if e.Kind != c.Kind && !combo {
		return false
	}
	if combo && e.ID != "" {
		last := c.Key[strings.LastIndex(c.Key, "/")+1:]
		return e.Lang == c.Lang && e.Fixture == c.Fixture && (last == e.ID || strings.HasPrefix(last, e.ID+"--"))
	}
	if c.Kind == "coverage" { // the key is <lang>-<kind>--<variant>, with no lang or fixture field
		base := e.Lang + "-" + e.Fixture
		if e.ID != "" {
			return c.Key == e.ID || strings.HasPrefix(c.Key, e.ID+"@")
		}
		return c.Key == base || strings.HasPrefix(c.Key, base+"--") || strings.HasPrefix(c.Key, base+"@")
	}
	if e.Lang != c.Lang || e.Fixture != c.Fixture {
		return false
	}
	return e.ID == "" || strings.HasSuffix(c.Key, "/"+e.ID)
}

// RemovedKeys returns the keys that the new tree lost, after pairing. Where a
// calls or cfg shape has fewer rows than before, the surplus counts as removed
// (the pairing cannot say which rows, so only the count is certain and the
// keys named are an arbitrary choice); the entries of allow are subtracted.
func RemovedKeys(changes []Change, allow []KeyChange) []Change {
	type group struct{ removed, added []Change }
	groups := map[string]*group{}
	var order []string
	var out []Change
	for _, c := range changes {
		if c.Class != Removed && c.Class != Added {
			continue
		}
		if !c.Ambiguous {
			if c.Class == Removed {
				out = append(out, c)
			}
			continue
		}
		g := c.Kind + "\x00" + c.Lang + "\x00" + c.Fixture + "\x00" + c.Shape
		if groups[g] == nil {
			groups[g] = &group{}
			order = append(order, g)
		}
		if c.Class == Removed {
			groups[g].removed = append(groups[g].removed, c)
		} else {
			groups[g].added = append(groups[g].added, c)
		}
	}
	for _, g := range order {
		r, a := groups[g].removed, len(groups[g].added)
		if len(r) > a {
			out = append(out, r[a:]...)
		}
	}
	var left []Change
next:
	for _, c := range out {
		for _, e := range allow {
			if e.covers(c) {
				continue next
			}
		}
		left = append(left, c)
	}
	return left
}
