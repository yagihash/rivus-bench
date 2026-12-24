// Package book is the order book of one symbol: price levels, best first, each a queue in the order of arrival.
package book

import "slices"

// The two sides of a book.
const (
	Buy  byte = 'B'
	Sell byte = 'S'
)

// Order is a resting limit order.
type Order struct {
	ID      int
	Ref     string
	Account string
	Symbol  string
	Side    byte
	Qty     int
	Price   int
	Note    string
	// Filled is how much of the order has traded; Qty is what is left of it.
	Filled int
}

// Quote is what a price level shows: its price, the quantity in it and how many orders make it up.
type Quote struct {
	Price  int
	Qty    int
	Orders int
}

type level struct {
	price int
	queue []*Order
}

// Book holds the two sides of one symbol.
type Book struct {
	Symbol string
	bids   []*level
	asks   []*level
}

// better says whether a price of the side comes before another one.
func better(side byte, a, b int) bool {
	if side == Buy {
		return a > b
	}
	return a < b
}

func (b *Book) levels(side byte) *[]*level {
	if side == Buy {
		return &b.bids
	}
	return &b.asks
}

// Add puts the order at the end of the queue of its price.
func (b *Book) Add(o *Order) {
	levels := b.levels(o.Side)
	i := 0
	for i < len(*levels) && better(o.Side, (*levels)[i].price, o.Price) {
		i++
	}
	if i == len(*levels) || (*levels)[i].price != o.Price {
		*levels = slices.Insert(*levels, i, &level{price: o.Price})
	}
	at := (*levels)[i]
	at.queue = append(at.queue, o)
}

// Remove takes the order off its queue, and drops a level that becomes empty.
func (b *Book) Remove(o *Order) {
	levels := b.levels(o.Side)
	for i, at := range *levels {
		j := slices.Index(at.queue, o)
		if j < 0 {
			continue
		}
		at.queue = slices.Delete(at.queue, j, j+1)
		if len(at.queue) == 0 {
			*levels = slices.Delete(*levels, i, i+1)
		}
		return
	}
}

// Depth returns up to n levels of a side, best first.
func (b *Book) Depth(side byte, n int) []Quote {
	var quotes []Quote
	for _, at := range *b.levels(side) {
		if len(quotes) == n {
			break
		}
		q := Quote{Price: at.price, Orders: len(at.queue)}
		for _, o := range at.queue {
			q.Qty += o.Qty
		}
		quotes = append(quotes, q)
	}
	return quotes
}

// Best returns the order of a side that trades first, or nil when the side is empty.
func (b *Book) Best(side byte) *Order {
	levels := *b.levels(side)
	if len(levels) == 0 {
		return nil
	}
	return levels[0].queue[0]
}
