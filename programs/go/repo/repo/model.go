package repo

import (
	"strconv"
	"strings"
)

// The two entities, their key types and their codecs.
type UserID string
type OrderID string
type User struct{ Name, Email string }
type Order struct {
	Item string
	Qty  int
}
type UserCodec struct{}
type OrderCodec struct{}

func (UserCodec) Enc(u User) string {
	return u.Name + "|" + u.Email
}

func (UserCodec) Dec(s string) User {
	n, e, _ := strings.Cut(s, "|")
	return User{n, e}
}

func (OrderCodec) Enc(o Order) string {
	return o.Item + "|" + strconv.Itoa(o.Qty)
}

func (OrderCodec) Dec(s string) Order {
	i, q, _ := strings.Cut(s, "|")
	n, _ := strconv.Atoi(q)
	return Order{i, n}
}
