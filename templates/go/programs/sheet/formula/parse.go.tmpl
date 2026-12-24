package formula

import (
	"errors"

	"github.com/yagihash/rivus-bench/programs/go/sheet/cell"
	"github.com/yagihash/rivus-bench/programs/go/sheet/lex"
)

type parser struct {
	toks []lex.Token
	pos  int
}

// Parse reads a formula, written without its leading equals sign.
func Parse(src string) (Node, error) {
	toks, err := lex.Scan(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	n, err := p.compare()
	if err != nil {
		return nil, err
	}
	if p.peek().Kind != lex.End {
		return nil, errors.New("trailing " + p.peek().Text)
	}
	return n, nil
}

func (p *parser) peek() lex.Token {
	return p.toks[p.pos]
}

func (p *parser) next() lex.Token {
	t := p.toks[p.pos]
	if t.Kind != lex.End {
		p.pos++
	}
	return t
}

func (p *parser) accept(symbol string) bool {
	t := p.peek()
	if t.Kind == lex.Symbol && t.Text == symbol {
		p.pos++
		return true
	}
	return false
}

func (p *parser) compare() (Node, error) {
	left, err := p.sum()
	if err != nil {
		return nil, err
	}
	for _, op := range []string{"<", ">", "="} {
		if p.accept(op) {
			right, err := p.sum()
			if err != nil {
				return nil, err
			}
			return &Binary{Op: op, Left: left, Right: right}, nil
		}
	}
	return left, nil
}

func (p *parser) sum() (Node, error) {
	left, err := p.term()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t.Kind != lex.Symbol || t.Text != "+" && t.Text != "-" && t.Text != "&" {
			return left, nil
		}
		p.next()
		right, err := p.term()
		if err != nil {
			return nil, err
		}
		left = &Binary{Op: t.Text, Left: left, Right: right}
	}
}

func (p *parser) term() (Node, error) {
	left, err := p.factor()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		if t.Kind != lex.Symbol || t.Text != "*" && t.Text != "/" {
			return left, nil
		}
		p.next()
		right, err := p.factor()
		if err != nil {
			return nil, err
		}
		left = &Binary{Op: t.Text, Left: left, Right: right}
	}
}

func (p *parser) factor() (Node, error) {
	t := p.next()
	switch {
	case t.Kind == lex.Number:
		return &Lit{Value: cell.Num(t.Num)}, nil
	case t.Kind == lex.Quoted:
		return &Lit{Value: cell.Str(t.Text)}, nil
	case t.Kind == lex.Name:
		if p.accept("(") {
			return p.call(t.Text)
		}
		return p.reference(t.Text)
	case t.Kind == lex.Symbol && t.Text == "(":
		n, err := p.compare()
		if err != nil {
			return nil, err
		}
		if !p.accept(")") {
			return nil, errors.New("missing )")
		}
		return n, nil
	}
	return nil, errors.New("unexpected " + t.Text)
}

func (p *parser) call(name string) (Node, error) {
	c := &Call{Name: name}
	if p.accept(")") {
		return c, nil
	}
	for {
		a, err := p.compare()
		if err != nil {
			return nil, err
		}
		c.Args = append(c.Args, a)
		if p.accept(")") {
			return c, nil
		}
		if !p.accept(",") {
			return nil, errors.New("missing , in " + name)
		}
	}
}

func (p *parser) reference(name string) (Node, error) {
	from, ok := cell.Parse(name)
	if !ok {
		return nil, errors.New("unknown name " + name)
	}
	if !p.accept(":") {
		return &Cell{Ref: from}, nil
	}
	end := p.next()
	to, ok := cell.Parse(end.Text)
	if !ok {
		return nil, errors.New("bad range end " + end.Text)
	}
	return &Span{Range: cell.Range{From: from, To: to}}, nil
}
