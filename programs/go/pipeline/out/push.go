package out

import (
	"strconv"

	"github.com/yagihash/rivus-bench/programs/go/pipeline/fakes"
	"github.com/yagihash/rivus-bench/programs/go/pipeline/pipe"
)

// Push is the receiver that sends a message on the wire. Prefix is the stage that makes the name of the message.
type Push struct {
	Conn   *fakes.Conn
	Prefix *pipe.Stage[string]
}

// Take sends the message of the record: its name and its id.
func (p *Push) Take(r pipe.Rec) {
	name := p.Prefix.Run(r.Name)
	pr := pipe.Zip[int, string](r.ID, name)
	p.Conn.Write(fakes.Frame{Kind: 3, N: pr.Key, Text: pr.Val + "#" + strconv.Itoa(pr.Key)})
}
