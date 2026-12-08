package mw

import (
	"fmt"
	"strings"

	"github.com/yagihash/rivus-bench/programs/go/eventloop/queue"
)

// Handler takes one event.
type Handler func(ev queue.Event)

// Middleware wraps a handler in another one.
type Middleware func(next Handler) Handler

// Chain wraps h in the middleware: the first of them is the outermost.
func Chain(h Handler, ms ...Middleware) Handler {
	for i := len(ms) - 1; i >= 0; i-- {
		h = ms[i](h)
	}
	return h
}

// Limit hands an event with a number above max to rejected, and the others to the next handler.
func Limit(max int, rejected func(queue.Event)) Middleware {
	return func(next Handler) Handler {
		return func(ev queue.Event) {
			if ev.N > max {
				rejected(ev)
				return
			}
			{{layer "limit"}}next(ev)
		}
	}
}

// Trim strips the blanks of the message.
func Trim() Middleware {
	return func(next Handler) Handler {
		return func(ev queue.Event) {
			ev.Msg = strings.TrimSpace(ev.Msg)
			{{layer "trim"}}next(ev)
		}
	}
}

// Log puts the text of the event, which fmt makes with its String method, to put and goes on.
func Log(put func(string)) Middleware {
	return func(next Handler) Handler {
		return func(ev queue.Event) {
			text := fmt.Sprint(ev)
			{{layer "log-put"}}put(text)
			next(ev)
		}
	}
}
