package wire

// The frame types: capitals go to the gateway, small letters come back.
const (
	TOpen      = 'O'
	TNew       = 'N'
	TModify    = 'M'
	TCancel    = 'C'
	TCancelAll = 'K'
	TDepth     = 'D'
	TExposure  = 'E'
	TClose     = 'Z'
	TAck       = 'a'
	TReject    = 'r'
	TLevel     = 'v'
	TFill      = 'f'
)

// The widths of the text fields.
const (
	wAccount = 8
	wOwner   = 16
	wRef     = 12
	wSymbol  = 8
	wNote    = 16
	wText    = 64
	wDay     = 12
	wState   = 8
)

// Message is anything that can be put on the wire.
type Message interface {
	Encode() []byte
}

// Open asks for a trading account.
type Open struct {
	Account string
	Owner   string
	Tier    byte
}

func (m Open) Encode() []byte {
	var e encoder
	e.text(m.Account, wAccount)
	e.text(m.Owner, wOwner)
	e.char(m.Tier)
	return e.frame(TOpen)
}

// ParseOpen reads the body of an Open frame.
func ParseOpen(body []byte) (Open, bool) {
	d := decoder{body: body}
	var m Open
	m.Account = d.text(wAccount)
	m.Owner = d.text(wOwner)
	m.Tier = d.char()
	return m, !d.bad
}

// NewOrder asks to put a limit order on the book.
type NewOrder struct {
	Account string
	Ref     string
	Symbol  string
	Side    byte
	Qty     int
	Price   int
	Note    string
}

func (m NewOrder) Encode() []byte {
	var e encoder
	e.text(m.Account, wAccount)
	e.text(m.Ref, wRef)
	e.text(m.Symbol, wSymbol)
	e.char(m.Side)
	e.num(m.Qty)
	e.num(m.Price)
	e.text(m.Note, wNote)
	return e.frame(TNew)
}

// ParseNew reads the body of a NewOrder frame.
func ParseNew(body []byte) (NewOrder, bool) {
	d := decoder{body: body}
	var m NewOrder
	m.Account = d.text(wAccount)
	m.Ref = d.text(wRef)
	m.Symbol = d.text(wSymbol)
	m.Side = d.char()
	m.Qty = d.num()
	m.Price = d.num()
	m.Note = d.text(wNote)
	return m, !d.bad
}

// Modify changes the quantity and the price of a resting order.
type Modify struct {
	Account string
	Ref     string
	Qty     int
	Price   int
}

func (m Modify) Encode() []byte {
	var e encoder
	e.text(m.Account, wAccount)
	e.text(m.Ref, wRef)
	e.num(m.Qty)
	e.num(m.Price)
	return e.frame(TModify)
}

// ParseModify reads the body of a Modify frame.
func ParseModify(body []byte) (Modify, bool) {
	d := decoder{body: body}
	var m Modify
	m.Account = d.text(wAccount)
	m.Ref = d.text(wRef)
	m.Qty = d.num()
	m.Price = d.num()
	return m, !d.bad
}

// Cancel takes one resting order off the book.
type Cancel struct {
	Account string
	Ref     string
}

func (m Cancel) Encode() []byte {
	var e encoder
	e.text(m.Account, wAccount)
	e.text(m.Ref, wRef)
	return e.frame(TCancel)
}

// ParseCancel reads the body of a Cancel frame.
func ParseCancel(body []byte) (Cancel, bool) {
	d := decoder{body: body}
	var m Cancel
	m.Account = d.text(wAccount)
	m.Ref = d.text(wRef)
	return m, !d.bad
}

// CancelAll takes every resting order of an account off the books.
type CancelAll struct {
	Account string
}

func (m CancelAll) Encode() []byte {
	var e encoder
	e.text(m.Account, wAccount)
	return e.frame(TCancelAll)
}

// ParseCancelAll reads the body of a CancelAll frame.
func ParseCancelAll(body []byte) (CancelAll, bool) {
	d := decoder{body: body}
	var m CancelAll
	m.Account = d.text(wAccount)
	return m, !d.bad
}

// Depth asks for the best price levels of a symbol.
type Depth struct {
	Symbol string
	Levels int
}

func (m Depth) Encode() []byte {
	var e encoder
	e.text(m.Symbol, wSymbol)
	e.num(m.Levels)
	return e.frame(TDepth)
}

// ParseDepth reads the body of a Depth frame.
func ParseDepth(body []byte) (Depth, bool) {
	d := decoder{body: body}
	var m Depth
	m.Symbol = d.text(wSymbol)
	m.Levels = d.num()
	return m, !d.bad
}

// Exposure asks for the open value of an account.
type Exposure struct {
	Account string
}

func (m Exposure) Encode() []byte {
	var e encoder
	e.text(m.Account, wAccount)
	return e.frame(TExposure)
}

// ParseExposure reads the body of an Exposure frame.
func ParseExposure(body []byte) (Exposure, bool) {
	d := decoder{body: body}
	var m Exposure
	m.Account = d.text(wAccount)
	return m, !d.bad
}

// Close asks for the settlement of the day.
type Close struct {
	Day string
}

func (m Close) Encode() []byte {
	var e encoder
	e.text(m.Day, wDay)
	return e.frame(TClose)
}

// ParseClose reads the body of a Close frame.
func ParseClose(body []byte) (Close, bool) {
	d := decoder{body: body}
	var m Close
	m.Day = d.text(wDay)
	return m, !d.bad
}
