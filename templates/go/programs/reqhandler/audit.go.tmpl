package main

import (
	"fmt"
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/reqhandler/fakes"
	"github.com/yagihash/rivus-bench/programs/go/reqhandler/req"
	"github.com/yagihash/rivus-bench/programs/go/reqhandler/svc"
)

// audit appends one line to the audit file; the request is written by its String method, which fmt calls.
func audit(fs *fakes.FS, r req.Request, res svc.Result) {
	defer closeAudit(fs)
	who := fmt.Sprint(r)
	line := who + " -> " + strconv.Itoa(res.Status)
	fs.Append("audit", line)
	{{sink "k-audit"}}sinkString("k-audit", line)
}

func closeAudit(fs *fakes.FS) {
	fs.Append("audit", "--")
}
