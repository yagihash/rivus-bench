// Package match crosses an incoming order against the other side of its book, best price first and oldest first.
package match

import "github.com/yagihash/rivus-bench/programs/go/exchange/book"

// Trade is one match of an incoming order with a resting one, at the price of the resting one.
type Trade struct {
	Symbol     string
	Price      int
	Qty        int
	Maker      *book.Order
	Taker      *book.Order
	MakerState string
	TakerState string
}

// Buyer returns the order of the trade that bought.
func (t Trade) Buyer() *book.Order {
	if t.Taker.Side == book.Buy {
		return t.Taker
	}
	return t.Maker
}

// Seller returns the order of the trade that sold.
func (t Trade) Seller() *book.Order {
	if t.Taker.Side == book.Buy {
		return t.Maker
	}
	return t.Taker
}

// Matcher matches orders on the books of a market.
type Matcher struct {
	Market *book.Market
}

// Cross trades the taker against the other side for as long as the prices allow, and takes filled orders off.
func (m Matcher) Cross(taker *book.Order) []Trade {
	side := book.Buy
	if taker.Side == book.Buy {
		side = book.Sell
	}
	b := m.Market.Book(taker.Symbol)
	var trades []Trade
	for taker.Qty > 0 {
		maker := b.Best(side)
		if maker == nil || !crosses(taker, maker) {
			break
		}
		qty := min(taker.Qty, maker.Qty)
		fill(taker, qty)
		fill(maker, qty)
		t := Trade{Symbol: taker.Symbol, Price: maker.Price, Qty: qty, Maker: maker, Taker: taker}
		t.MakerState = state(maker)
		t.TakerState = state(taker)
		trades = append(trades, t)
		if maker.Qty == 0 {
			m.Market.Pull(maker)
		}
	}
	return trades
}

func crosses(taker, maker *book.Order) bool {
	if taker.Side == book.Buy {
		return maker.Price <= taker.Price
	}
	return maker.Price >= taker.Price
}

func fill(o *book.Order, qty int) {
	o.Qty -= qty
	o.Filled += qty
}

func state(o *book.Order) string {
	switch {
	case o.Qty == 0:
		return "filled"
	case o.Filled > 0:
		return "partial"
	default:
		return "open"
	}
}
