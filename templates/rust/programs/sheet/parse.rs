// parse: reads the tokens of a formula into its tree.
use crate::cell::{Range, Ref};
use crate::formula::Node;
use crate::lex::{self, Token};
use crate::value::Value;

struct Parser {
    toks: Vec<Token>,
    pos: usize,
}

/// parse reads a formula, written without its leading equals sign.
pub fn parse(src: &str) -> Result<Node, String> {
    {{probe}}
    let mut parser = Parser { toks: lex::scan(src)?, pos: 0 };
    let node = parser.compare()?;
    if *parser.peek() != Token::End {
        return Err(format!("trailing {}", parser.peek().text()));
    }
    Ok(node)
}

impl Parser {
    fn peek(&self) -> &Token {
        {{probe}}
        &self.toks[self.pos]
    }

    fn next(&mut self) -> Token {
        {{probe}}
        let token = self.toks[self.pos].clone();
        if token != Token::End {
            self.pos += 1;
        }
        token
    }

    fn accept(&mut self, symbol: char) -> bool {
        {{probe}}
        let found = *self.peek() == Token::Symbol(symbol);
        if found {
            self.pos += 1;
        }
        found
    }

    fn compare(&mut self) -> Result<Node, String> {
        {{probe}}
        let left = self.sum()?;
        for op in ['<', '>', '='] {
            if self.accept(op) {
                let right = self.sum()?;
                return Ok(Node::Binary(op, Box::new(left), Box::new(right)));
            }
        }
        Ok(left)
    }

    fn sum(&mut self) -> Result<Node, String> {
        {{probe}}
        let mut left = self.term()?;
        while let Token::Symbol(op @ ('+' | '-' | '&')) = *self.peek() {
            self.next();
            let right = self.term()?;
            left = Node::Binary(op, Box::new(left), Box::new(right));
        }
        Ok(left)
    }

    fn term(&mut self) -> Result<Node, String> {
        {{probe}}
        let mut left = self.factor()?;
        while let Token::Symbol(op @ ('*' | '/')) = *self.peek() {
            self.next();
            let right = self.factor()?;
            left = Node::Binary(op, Box::new(left), Box::new(right));
        }
        Ok(left)
    }

    fn factor(&mut self) -> Result<Node, String> {
        {{probe}}
        match self.next() {
            Token::Number(n) => Ok(Node::Lit(Value::num(n))),
            Token::Quoted(s) => Ok(Node::Lit(Value::text(&s))),
            Token::Name(name) => {
                if self.accept('(') {
                    self.call(name)
                } else {
                    self.reference(&name)
                }
            }
            Token::Symbol('(') => {
                let node = self.compare()?;
                if !self.accept(')') {
                    return Err("missing )".to_string());
                }
                Ok(node)
            }
            other => Err(format!("unexpected {}", other.text())),
        }
    }

    fn call(&mut self, name: String) -> Result<Node, String> {
        {{probe}}
        let mut args = Vec::new();
        if self.accept(')') {
            return Ok(Node::Call(name, args));
        }
        loop {
            args.push(self.compare()?);
            if self.accept(')') {
                return Ok(Node::Call(name, args));
            }
            if !self.accept(',') {
                return Err(format!("missing , in {name}"));
            }
        }
    }

    fn reference(&mut self, name: &str) -> Result<Node, String> {
        {{probe}}
        let Some(from) = Ref::parse(name) else {
            return Err(format!("unknown name {name}"));
        };
        if !self.accept(':') {
            return Ok(Node::Cell(from));
        }
        let end = self.next().text();
        let Some(to) = Ref::parse(&end) else {
            return Err(format!("bad range end {end}"));
        };
        Ok(Node::Span(Range { from, to }))
    }
}
