package fakes

// Row is a row of the fake database: an int key and fields.
type Row struct {
	Key  int
	Name string
	Qty  int
	Note string
}

// DB is a fake database: the rows in insertion order, found by linear search.
type DB struct {
	rows []Row
}

// Insert adds a row at the end.
func (d *DB) Insert(r Row) {
	d.rows = append(d.rows, r)
}

// Get returns the first row with the key.
func (d *DB) Get(key int) (Row, bool) {
	for _, r := range d.rows {
		if r.Key == key {
			return r, true
		}
	}
	return Row{}, false
}

// Update replaces the first row with the same key and says whether there was one.
func (d *DB) Update(r Row) bool {
	for i := range d.rows {
		if d.rows[i].Key == r.Key {
			d.rows[i] = r
			return true
		}
	}
	return false
}

// Scan returns the rows in insertion order.
func (d *DB) Scan() []Row {
	return d.rows
}
