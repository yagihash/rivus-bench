package wire

// Ack says that an order is on the book, or has left it.
type Ack struct {
	Ref   string
	ID    int
	Qty   int
	Price int
}

func (m Ack) Encode() []byte {
	var e encoder
	e.text(m.Ref, wRef)
	e.num(m.ID)
	e.num(m.Qty)
	e.num(m.Price)
	return e.frame(TAck)
}

// ParseAck reads the body of an Ack frame.
func ParseAck(body []byte) (Ack, bool) {
	d := decoder{body: body}
	var m Ack
	m.Ref = d.text(wRef)
	m.ID = d.num()
	m.Qty = d.num()
	m.Price = d.num()
	return m, !d.bad
}

// Reject says why a request was refused.
type Reject struct {
	Ref  string
	Text string
}

func (m Reject) Encode() []byte {
	var e encoder
	e.text(m.Ref, wRef)
	e.text(m.Text, wText)
	return e.frame(TReject)
}

// ParseReject reads the body of a Reject frame.
func ParseReject(body []byte) (Reject, bool) {
	d := decoder{body: body}
	var m Reject
	m.Ref = d.text(wRef)
	m.Text = d.text(wText)
	return m, !d.bad
}

// Level is one price level of a depth answer.
type Level struct {
	Side   byte
	Price  int
	Qty    int
	Orders int
}

func (m Level) Encode() []byte {
	var e encoder
	e.char(m.Side)
	e.num(m.Price)
	e.num(m.Qty)
	e.num(m.Orders)
	return e.frame(TLevel)
}

// ParseLevel reads the body of a Level frame.
func ParseLevel(body []byte) (Level, bool) {
	d := decoder{body: body}
	var m Level
	m.Side = d.char()
	m.Price = d.num()
	m.Qty = d.num()
	m.Orders = d.num()
	return m, !d.bad
}

// Fill tells a member that an order has traded.
type Fill struct {
	Ref   string
	State string
	Price int
	Qty   int
}

func (m Fill) Encode() []byte {
	var e encoder
	e.text(m.Ref, wRef)
	e.text(m.State, wState)
	e.num(m.Price)
	e.num(m.Qty)
	return e.frame(TFill)
}

// ParseFill reads the body of a Fill frame.
func ParseFill(body []byte) (Fill, bool) {
	d := decoder{body: body}
	var m Fill
	m.Ref = d.text(wRef)
	m.State = d.text(wState)
	m.Price = d.num()
	m.Qty = d.num()
	return m, !d.bad
}
