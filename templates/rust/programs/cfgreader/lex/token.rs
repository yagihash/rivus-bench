// token: what the lexer makes of the characters, and the error it stops with.
use std::fmt;

/// Tok is a token of a config text.
#[derive(Clone, PartialEq)]
pub enum Tok {
    Word(String),
    Num(i64),
    Eq,
    Open,
    Close,
    Eol,
}

/// LexError is a character that no token starts with.
pub struct LexError {
    pub ch: char,
    pub at: usize,
}

impl fmt::Display for LexError {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        {{probe}}
        write!(f, "bad char {:?} at {}", self.ch, self.at)
    }
}
