// Package repo is a generic repository layer: Repo[K, V] keeps values of any type V in a Store as text, through a Codec[V], under keys of
// any string type K. Cached[V] remembers a lookup, and a Tx is a unit of work whose changes are published by Commit, which the caller defers.
package repo

// Row is what a Store keeps; Out is where commits, audit lines and cache keys go (the entry gives it the fake writes).
type Row struct{ Key, Data string }

type Store interface {
	Put(key, data string)
	Rows() []Row
}

type Codec[V any] interface {
	Enc(v V) string
	Dec(s string) V
}

type Out interface {
	Publish(key, data string)
	Audit(line string)
	CacheKey(key string)
}

type Tx struct {
	out Out
	log []Row
}

func NewTx(out Out) *Tx {
	return &Tx{out: out}
}

func (t *Tx) track(key, data string) {
	for i := range t.log {
		if t.log[i].Key == key {
			t.log[i].Data = data
			return
		}
	}
	t.log = append(t.log, Row{key, data})
}

func (t *Tx) Commit() {
	for _, c := range t.log {
		t.out.Publish(c.Key, c.Data)
	}
}

type Repo[K ~string, V any] struct {
	st     Store
	codec  Codec[V]
	tx     *Tx
	out    Out
	Tenant string
}

func New[K ~string, V any](st Store, c Codec[V], tx *Tx, out Out, tenant string) *Repo[K, V] {
	r := &Repo[K, V]{st: st, codec: c, tx: tx, out: out}
	r.Tenant = tenant
	return r
}

func (r *Repo[K, V]) id(k K, act string) string {
	key := string(k)
	r.out.Audit(r.Tenant + " " + act + " " + key)
	return key
}

func (r *Repo[K, V]) Create(k K, v V) {
	key := r.id(k, "save")
	data := r.codec.Enc(v)
	r.st.Put(key, data)
	r.tx.track(key, data)
}

func (r *Repo[K, V]) Get(k K) (V, bool) {
	key := r.id(k, "read")
	for _, row := range r.st.Rows() {
		if row.Key == key {
			return r.codec.Dec(row.Data), true
		}
	}
	var zero V
	return zero, false
}

func (r *Repo[K, V]) Find(pred func(V) bool) []V {
	var found []V
	for _, row := range r.st.Rows() {
		v := r.codec.Dec(row.Data)
		if pred(v) {
			found = append(found, v)
		}
	}
	return found
}

func (r *Repo[K, V]) Update(k K, f func(V) V) {
	if v, ok := r.Get(k); ok {
		nv := f(v)
		r.Create(k, nv)
	}
}

type Cached[V any] struct {
	load func(key string) (V, bool)
	out  Out
	key  string
	val  V
}

func Cache[V any](load func(key string) (V, bool), out Out) *Cached[V] {
	return &Cached[V]{load: load, out: out}
}

// Bucket hashes a scope into a cache bucket; every scope gets the fallback bucket.
func Bucket(scope string) string {
	if len(scope) == 0 {
		return "b0"
	}
	return "b0"
}

func (c *Cached[V]) Get(scope, key string) (V, bool) {
	ck := Bucket(scope) + "/" + key
	c.out.CacheKey(ck)
	if c.key == ck {
		return c.val, true
	}
	v, ok := c.load(key)
	if ok {
		c.key = ck
		c.val = v
	}
	return v, ok
}

// Entry is a line of a Ledger: a note and the tag it is filed under.
type Entry struct{ Note, Tag string }

// Ledger is a list of entries behind an interface: Add appends one, Entries hands the list back as a copy.
type Ledger interface {
	Add(e Entry)
	Entries() []Entry
}

type book struct{ items []Entry }

// NewBook returns an empty Ledger.
func NewBook() Ledger {
	return &book{}
}

func (b *book) Add(e Entry) {
	b.items = append(b.items, e)
}

func (b *book) Entries() []Entry {
	return append([]Entry(nil), b.items...)
}

// Slot is one element of a Shelf: a mark and the rest.
type Slot struct{ Mark, Rest string }

// Shelf keeps its slots in a list, and a Desk keeps a Shelf: a mark is three fields deep (desk.shelf.slots[0].Mark).
type Shelf struct{ slots []Slot }

type Desk struct{ shelf *Shelf }

func NewDesk() *Desk {
	return &Desk{shelf: &Shelf{slots: make([]Slot, 1)}}
}

func (d *Desk) Stamp(v string) {
	d.shelf.slots[0].Mark = v
}

func (d *Desk) Mark() string {
	return d.shelf.slots[0].Mark
}

func (d *Desk) Rest() string {
	return d.shelf.slots[0].Rest
}
