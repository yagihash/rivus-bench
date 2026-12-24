// Package gateway takes the byte stream of the members, checks each request and keeps the books.
package gateway

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/exchange/account"
	"github.com/yagihash/rivus-bench/programs/go/exchange/book"
	"github.com/yagihash/rivus-bench/programs/go/exchange/ledger"
	"github.com/yagihash/rivus-bench/programs/go/exchange/match"
	"github.com/yagihash/rivus-bench/programs/go/exchange/settle"
	"github.com/yagihash/rivus-bench/programs/go/exchange/tape"
	"github.com/yagihash/rivus-bench/programs/go/exchange/wire"
)

// Out is what the gateway writes: replies to the members, the blotter of accepted orders, the audit trail, the
// exposure report, the journal of the ledger, the tape and the settlement file.
type Out interface {
	Send(frame []byte)
	Blot(o *book.Order)
	Audit(line string)
	Exposure(line string)
	Post(e ledger.Entry)
	Print(line string)
	Settle(line string)
}

// Gateway is one session of the order gateway.
type Gateway struct {
	stream   wire.Reframer
	accounts *account.Registry
	market   *book.Market
	matcher  match.Matcher
	ledger   *ledger.Ledger
	tape     *tape.Tape
	out      Out
	routes   map[byte]func(body []byte) bool
	lastID   int
}

// New returns a gateway that writes to out.
func New(out Out) *Gateway {
	market := book.NewMarket()
	g := &Gateway{accounts: account.NewRegistry(), market: market, matcher: match.Matcher{Market: market}, ledger: ledger.New(), tape: tape.New(), out: out}
	g.routes = map[byte]func(body []byte) bool{
		wire.TOpen: func(body []byte) bool {
			m, ok := wire.ParseOpen(body)
			if ok {
				g.open(m)
			}
			return ok
		},
		wire.TNew: func(body []byte) bool {
			m, ok := wire.ParseNew(body)
			if ok {
				g.enter(m)
			}
			return ok
		},
		wire.TModify: func(body []byte) bool {
			m, ok := wire.ParseModify(body)
			if ok {
				g.modify(m)
			}
			return ok
		},
		wire.TCancel: func(body []byte) bool {
			m, ok := wire.ParseCancel(body)
			if ok {
				g.cancel(m)
			}
			return ok
		},
		wire.TCancelAll: func(body []byte) bool {
			m, ok := wire.ParseCancelAll(body)
			if ok {
				g.cancelAll(m)
			}
			return ok
		},
		wire.TDepth: func(body []byte) bool {
			m, ok := wire.ParseDepth(body)
			if ok {
				g.depth(m)
			}
			return ok
		},
		wire.TExposure: func(body []byte) bool {
			m, ok := wire.ParseExposure(body)
			if ok {
				g.exposure(m)
			}
			return ok
		},
		wire.TClose: func(body []byte) bool {
			m, ok := wire.ParseClose(body)
			if ok {
				g.closeDay(m)
			}
			return ok
		},
	}
	return g
}

// Receive takes the next chunk of the stream and serves the requests that are whole now.
func (g *Gateway) Receive(chunk []byte) {
	for _, f := range g.stream.Feed(chunk) {
		route, known := g.routes[f.Type]
		if !known || !route(f.Body) {
			g.reject("", "bad frame")
		}
	}
}

func (g *Gateway) reply(m wire.Message) {
	g.out.Send(m.Encode())
}

func (g *Gateway) reject(ref, text string) {
	g.reply(wire.Reject{Ref: ref, Text: text})
}

func (g *Gateway) ack(o *book.Order) {
	g.reply(wire.Ack{Ref: o.Ref, ID: o.ID, Qty: o.Qty, Price: o.Price})
}

func (g *Gateway) open(m wire.Open) {
	limits := account.Retail
	if m.Tier == 'P' {
		limits = account.Professional
	}
	ok := g.accounts.Add(&account.Account{ID: m.Account, Owner: m.Owner, Limits: limits})
	if !ok {
		g.reject(m.Account, "account exists")
	}
}

// permit says whether the account may have an order of this size and price, and tells the member why not.
func (g *Gateway) permit(a *account.Account, ref string, qty, price int) bool {
	if err := g.accounts.Check(a, qty, price); err != nil {
		g.reject(ref, err.Error())
		return false
	}
	return true
}

// place puts a permitted order on its book and counts it as open.
func (g *Gateway) place(a *account.Account, o *book.Order) {
	a.Open += o.Qty * o.Price
	g.market.Rest(o)
}

func (g *Gateway) enter(m wire.NewOrder) {
	a, ok := g.accounts.Find(m.Account)
	if !ok {
		g.reject(m.Ref, "unknown account "+m.Account)
		return
	}
	if _, taken := g.market.Find(m.Account, m.Ref); taken {
		g.reject(m.Ref, "duplicate "+m.Ref)
		return
	}
	if !g.permit(a, m.Ref, m.Qty, m.Price) {
		return
	}
	g.lastID++
	o := &book.Order{ID: g.lastID, Ref: m.Ref, Account: m.Account, Symbol: m.Symbol, Side: m.Side, Qty: m.Qty, Price: m.Price, Note: m.Note}
	trades := g.matcher.Cross(o)
	g.clear(trades)
	if o.Qty > 0 {
		g.place(a, o)
	}
	g.ack(o)
	g.out.Blot(o)
}

// modify keeps the place of an order in its queue when only its quantity goes down; any other change sends it to the
// back of the queue of its price.
func (g *Gateway) modify(m wire.Modify) {
	o, ok := g.market.Find(m.Account, m.Ref)
	if !ok {
		g.reject(m.Ref, "no order "+m.Ref)
		return
	}
	a, _ := g.accounts.Find(m.Account)
	if m.Price == o.Price && m.Qty > 0 && m.Qty <= o.Qty {
		a.Open -= (o.Qty - m.Qty) * o.Price
		o.Qty = m.Qty
		g.ack(o)
		return
	}
	held := o.Qty * o.Price
	a.Open -= held
	allowed := g.permit(a, m.Ref, m.Qty, m.Price)
	a.Open += held
	if !allowed {
		return
	}
	g.withdraw(a, o)
	changed := &book.Order{ID: o.ID, Ref: o.Ref, Account: o.Account, Symbol: o.Symbol, Side: o.Side, Qty: m.Qty, Price: m.Price, Note: o.Note, Filled: o.Filled}
	g.clear(g.matcher.Cross(changed))
	if changed.Qty > 0 {
		g.place(a, changed)
	}
	g.ack(changed)
}

func (g *Gateway) withdraw(a *account.Account, o *book.Order) {
	g.market.Pull(o)
	a.Open -= o.Qty * o.Price
}

func (g *Gateway) cancel(m wire.Cancel) {
	o, ok := g.market.Find(m.Account, m.Ref)
	if !ok {
		g.reject(m.Ref, "no order "+m.Ref)
		return
	}
	a, _ := g.accounts.Find(m.Account)
	g.withdraw(a, o)
	g.ack(o)
	g.out.Audit("cancel " + o.Account + " " + o.Ref)
}

func (g *Gateway) cancelAll(m wire.CancelAll) {
	a, ok := g.accounts.Find(m.Account)
	if !ok {
		g.reject("", "unknown account "+m.Account)
		return
	}
	for _, o := range g.market.Of(m.Account) {
		g.withdraw(a, o)
		g.out.Audit("mass cancel " + o.Ref + " " + o.Note)
	}
}

func (g *Gateway) depth(m wire.Depth) {
	b := g.market.Book(m.Symbol)
	for _, side := range []byte{book.Buy, book.Sell} {
		for _, q := range b.Depth(side, m.Levels) {
			g.reply(wire.Level{Side: side, Price: q.Price, Qty: q.Qty, Orders: q.Orders})
		}
	}
}

func (g *Gateway) exposure(m wire.Exposure) {
	a, ok := g.accounts.Find(m.Account)
	if !ok {
		g.reject("", "unknown account "+m.Account)
		return
	}
	g.out.Exposure(a.Owner + " " + strconv.Itoa(a.Open))
}

// clear does what follows from the trades: the maker has less open, both sides are told, the ledger is posted and
// the trade is printed.
func (g *Gateway) clear(trades []match.Trade) {
	for _, t := range trades {
		if maker, ok := g.accounts.Find(t.Maker.Account); ok {
			maker.Open -= t.Qty * t.Price
		}
		g.fill(t.Maker.Ref, t.MakerState, t.Price, t.Qty)
		g.fill(t.Taker.Ref, t.TakerState, t.Price, t.Qty)
		for _, e := range g.ledger.Record(t.Buyer(), t.Seller(), t.Price, t.Qty) {
			g.out.Post(e)
		}
		line := g.tape.Add(t.Symbol, t.Price, t.Qty)
		g.out.Print(line)
	}
}

func (g *Gateway) fill(ref, state string, price, qty int) {
	g.reply(wire.Fill{Ref: ref, State: state, Price: price, Qty: qty})
}

// closeDay writes the settlement file.
func (g *Gateway) closeDay(m wire.Close) {
	for _, s := range settle.Net(g.ledger, g.tape) {
		g.out.Settle(s.Line(m.Day))
	}
}
