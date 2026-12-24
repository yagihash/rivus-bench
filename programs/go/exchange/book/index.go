package book

// key names a resting order as its owner does.
type key struct {
	account string
	ref     string
}

// Market holds the books of all symbols and finds a resting order by account and reference.
type Market struct {
	books map[string]*Book
	index map[key]*Order
	open  []*Order
}

// NewMarket returns a market without books.
func NewMarket() *Market {
	return &Market{books: map[string]*Book{}, index: map[key]*Order{}}
}

// Book returns the book of the symbol, and makes it when the symbol is new.
func (m *Market) Book(symbol string) *Book {
	b, ok := m.books[symbol]
	if !ok {
		b = &Book{Symbol: symbol}
		m.books[symbol] = b
	}
	return b
}

// Find returns the resting order of the account that has the reference.
func (m *Market) Find(account, ref string) (*Order, bool) {
	o, ok := m.index[key{account, ref}]
	return o, ok
}

// Rest puts an order on the book of its symbol.
func (m *Market) Rest(o *Order) {
	m.index[key{o.Account, o.Ref}] = o
	m.open = append(m.open, o)
	m.Book(o.Symbol).Add(o)
}

// Pull takes a resting order off its book.
func (m *Market) Pull(o *Order) {
	delete(m.index, key{o.Account, o.Ref})
	if i := indexOf(m.open, o); i >= 0 {
		m.open = append(m.open[:i], m.open[i+1:]...)
	}
	m.Book(o.Symbol).Remove(o)
}

// Of returns the resting orders of the account, oldest first.
func (m *Market) Of(account string) []*Order {
	var mine []*Order
	for _, o := range m.open {
		if o.Account == account {
			mine = append(mine, o)
		}
	}
	return mine
}

func indexOf(orders []*Order, o *Order) int {
	for i, x := range orders {
		if x == o {
			return i
		}
	}
	return -1
}
