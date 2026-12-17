package xform

// Item is an entry of an item table: its value and the note beside it; Items keeps them under their keys.
type Item struct{ Val, Note string }
type Items map[string]Item

// Overlay copies the items of base into a new table, and then the items of top over them.
func Overlay(base, top Items) Items {
	out := Items{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range top {
		out[k] = v
	}
	return out
}

// Find searches the table for a key, one entry after the other; no such key gives an empty item.
func Find(items Items, key string) Item {
	for k, v := range items {
		if k == key {
			return v
		}
	}
	return Item{}
}
