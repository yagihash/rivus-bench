package main

import (
	"github.com/yagihash/rivus-bench/programs/go/reqhandler/fakes"
	"github.com/yagihash/rivus-bench/programs/go/reqhandler/svc"
)

// respond writes the status, the body and, if there is one, the pushed message to the connection.
func respond(out *fakes.Conn, res svc.Result) {
	out.Write(fakes.Frame{Kind: 3, N: res.Status})
	{{sink "k-status"}}sink("k-status", res.Status)
	out.Write(fakes.Frame{Kind: 4, Text: res.Body})
	{{sink "k-body"}}sinkString("k-body", res.Body)
	if res.Push != "" {
		out.Write(fakes.Frame{Kind: 5, Text: res.Push})
		{{sink "k-push"}}sinkString("k-push", res.Push)
	}
}
