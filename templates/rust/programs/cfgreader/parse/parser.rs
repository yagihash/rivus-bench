// parser: `match` on the tokens of a line. `?` turns a LexError into a ParseError through From.
use crate::lex_lexer::lex;
use crate::lex_token::{LexError, Tok};
use crate::parse_config::{Config, Entry, Val};
use std::fmt;

/// ParseError is what parse answers with.
pub enum ParseError {
    Lex(String),
    Line(usize),
}

impl From<LexError> for ParseError {
    fn from(e: LexError) -> ParseError {
        {{probe}}
        ParseError::Lex(format!("{}", e))
    }
}

impl fmt::Display for ParseError {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        {{probe}}
        match self {
            ParseError::Lex(m) => write!(f, "lex: {}", m),
            ParseError::Line(n) => write!(f, "line {}: not a key", n),
        }
    }
}

/// parse reads the text into c; names in a section are written "section.key".
pub fn parse(text: &str, c: &mut Config) -> Result<(), ParseError> {
    {{probe}}
    let toks = {{layer "lex"}}lex(text)?;
    let mut section = String::new();
    let mut line = 1;
    let mut i = 0;
    while i < toks.len() {
        match (&toks[i], toks.get(i + 1), toks.get(i + 2)) {
            (Tok::Eol, _, _) => {
                line += 1;
                i += 1;
            }
            (Tok::Open, Some(Tok::Word(w)), Some(Tok::Close)) => {
                section = format!("{}.", w);
                i += 3;
            }
            (Tok::Word(k), Some(Tok::Eq), Some(v)) => {
                let val = if let Tok::Num(n) = v { Val::Int(*n) } else { Val::Text(word(v)) };
                c.entries.push(Entry { name: format!("{}{}", section, k), val });
                i += 3;
            }
            _ => return Err(ParseError::Line(line)),
        }
    }
    Ok(())
}

fn word(t: &Tok) -> String {
    {{probe}}
    match t {
        Tok::Word(w) => w.clone(),
        _ => String::new(),
    }
}
