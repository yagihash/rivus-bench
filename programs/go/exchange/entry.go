package main

import (
	"github.com/yagihash/rivus-bench/programs/go/exchange/book"
	"github.com/yagihash/rivus-bench/programs/go/exchange/gateway"
	"github.com/yagihash/rivus-bench/programs/go/exchange/wire"
)

// bookBuild opens an account, puts two bids and an offer on a book and asks for the depth of it.
func bookBuild() {
	out := newEffects()
	in := typed()
	g := gateway.New(out)
	serve(g, send(16,
		wire.Open{Account: in.Account, Owner: in.Owner, Tier: 'P'},
		wire.NewOrder{Account: in.Account, Ref: in.Ref, Symbol: in.Symbol, Side: book.Buy, Qty: in.Qty, Price: in.Price, Note: in.Note},
		wire.NewOrder{Account: in.Account, Ref: in.Ref2, Symbol: in.Symbol, Side: book.Buy, Qty: in.Qty2, Price: in.Price2, Note: "day"},
		wire.NewOrder{Account: in.Account, Ref: "offer", Symbol: in.Symbol, Side: book.Sell, Qty: 3, Price: 5000, Note: in.Note2},
		wire.Depth{Symbol: in.Symbol, Levels: 5},
	))
	receive(out)
}

// bookAmend changes a resting order, cancels another one and reports what the account has open.
func bookAmend() {
	out := newEffects()
	in := typed()
	g := gateway.New(out)
	serve(g, send(7,
		wire.Open{Account: in.Account, Owner: in.Owner, Tier: 'P'},
		wire.NewOrder{Account: in.Account, Ref: in.Ref, Symbol: in.Symbol, Side: book.Sell, Qty: 40, Price: in.Price, Note: in.Note},
		wire.NewOrder{Account: in.Account, Ref: in.Ref2, Symbol: in.Symbol, Side: book.Sell, Qty: in.Qty2, Price: 75, Note: in.Note2},
		wire.Modify{Account: in.Account, Ref: in.Ref, Qty: in.Qty, Price: in.Price},
		wire.Cancel{Account: in.Account, Ref: in.Ref2},
		wire.Exposure{Account: in.Account},
	))
	receive(out)
}

// bookRefuse sends orders that the gateway must refuse: one over the size of a retail account, one for an account
// that is not open, one with a reference that is in use and a cancel of an order that is not there.
func bookRefuse() {
	out := newEffects()
	in := typed()
	g := gateway.New(out)
	serve(g, send(64,
		wire.Open{Account: "house", Owner: in.Owner, Tier: 'R'},
		wire.NewOrder{Account: "house", Ref: in.Ref, Symbol: in.Symbol, Side: book.Buy, Qty: 900, Price: in.Price, Note: in.Note},
		wire.NewOrder{Account: in.Account2, Ref: "stray", Symbol: in.Symbol, Side: book.Buy, Qty: in.Qty, Price: 10, Note: in.Note},
		wire.NewOrder{Account: "house", Ref: "first", Symbol: in.Symbol, Side: book.Buy, Qty: 20, Price: 30, Note: "day"},
		wire.NewOrder{Account: "house", Ref: "first", Symbol: in.Symbol, Side: book.Buy, Qty: in.Qty2, Price: in.Price2, Note: in.Note2},
		wire.Cancel{Account: "house", Ref: in.Ref2},
		wire.Exposure{Account: "house"},
	))
	receive(out)
}

// bookSweep has two accounts on one book, takes every order of the first one off and asks for what is left.
func bookSweep() {
	out := newEffects()
	in := typed()
	g := gateway.New(out)
	serve(g, send(33,
		wire.Open{Account: in.Account, Owner: "desk one", Tier: 'P'},
		wire.Open{Account: in.Account2, Owner: in.Owner, Tier: 'P'},
		wire.NewOrder{Account: in.Account, Ref: in.Ref, Symbol: in.Symbol, Side: book.Buy, Qty: in.Qty, Price: in.Price, Note: in.Note},
		wire.NewOrder{Account: in.Account2, Ref: in.Ref2, Symbol: in.Symbol, Side: book.Buy, Qty: in.Qty2, Price: in.Price2, Note: in.Note2},
		wire.CancelAll{Account: in.Account},
		wire.Depth{Symbol: in.Symbol, Levels: 3},
		wire.Exposure{Account: in.Account2},
	))
	receive(out)
}

// bookCross has a buyer take what two offers of another account hold, as far as the size of the order goes.
func bookCross() {
	out := newEffects()
	in := typed()
	g := gateway.New(out)
	serve(g, send(48,
		wire.Open{Account: in.Account, Owner: "desk one", Tier: 'P'},
		wire.Open{Account: in.Account2, Owner: in.Owner, Tier: 'P'},
		wire.NewOrder{Account: in.Account, Ref: in.Ref, Symbol: in.Symbol, Side: book.Sell, Qty: in.Qty, Price: in.Price, Note: in.Note},
		wire.NewOrder{Account: in.Account, Ref: "second", Symbol: in.Symbol, Side: book.Sell, Qty: 8, Price: in.Price2, Note: "day"},
		wire.NewOrder{Account: in.Account2, Ref: in.Ref2, Symbol: in.Symbol, Side: book.Buy, Qty: 10, Price: 2000, Note: in.Note2},
		wire.Depth{Symbol: in.Symbol, Levels: 5},
	))
	receive(out)
}

// bookTake sends one typed order against a book that already offers at two prices.
func bookTake() {
	out := newEffects()
	in := typed()
	g := gateway.New(out)
	serve(g, send(21,
		wire.Open{Account: "maker", Owner: "desk one", Tier: 'P'},
		wire.Open{Account: in.Account, Owner: in.Owner, Tier: 'P'},
		wire.NewOrder{Account: "maker", Ref: "low", Symbol: "ACME", Side: book.Sell, Qty: 40, Price: 25, Note: "resting"},
		wire.NewOrder{Account: "maker", Ref: "high", Symbol: "ACME", Side: book.Sell, Qty: 40, Price: 55, Note: "resting"},
		wire.NewOrder{Account: in.Account, Ref: in.Ref, Symbol: "ACME", Side: book.Buy, Qty: in.Qty, Price: in.Price, Note: in.Note},
		wire.Depth{Symbol: "ACME", Levels: 2},
		wire.Exposure{Account: in.Account},
	))
	receive(out)
}

// bookClose has two accounts trade and then settles the day.
func bookClose() {
	out := newEffects()
	in := typed()
	g := gateway.New(out)
	serve(g, send(56,
		wire.Open{Account: in.Account, Owner: "desk one", Tier: 'P'},
		wire.Open{Account: in.Account2, Owner: in.Owner, Tier: 'P'},
		wire.NewOrder{Account: in.Account, Ref: in.Ref, Symbol: in.Symbol, Side: book.Sell, Qty: in.Qty, Price: in.Price, Note: in.Note},
		wire.NewOrder{Account: in.Account2, Ref: in.Ref2, Symbol: in.Symbol, Side: book.Buy, Qty: in.Qty2, Price: in.Price2, Note: in.Note2},
		wire.Close{Day: in.Day},
	))
	receive(out)
}
