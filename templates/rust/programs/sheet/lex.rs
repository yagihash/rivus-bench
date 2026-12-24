// lex: splits the text of a formula into tokens.

#[derive(Clone, PartialEq)]
pub enum Token {
    End,
    Number(i64),
    Name(String),
    Quoted(String),
    Symbol(char),
}

impl Token {
    /// text is the token as it was written.
    pub fn text(&self) -> String {
        {{probe}}
        match self {
            Token::End => String::new(),
            Token::Number(n) => n.to_string(),
            Token::Name(s) | Token::Quoted(s) => s.clone(),
            Token::Symbol(c) => c.to_string(),
        }
    }
}

/// scan returns the tokens of a formula, with an End token last.
pub fn scan(src: &str) -> Result<Vec<Token>, String> {
    {{probe}}
    let bytes = src.as_bytes();
    let mut toks = Vec::new();
    let mut i = 0;
    while i < bytes.len() {
        let c = bytes[i];
        if c == b' ' {
            i += 1;
        } else if c.is_ascii_digit() {
            let mut j = i;
            while j < bytes.len() && bytes[j].is_ascii_digit() {
                j += 1;
            }
            let Ok(n) = src[i..j].parse() else {
                return Err(format!("number too large {}", &src[i..j]));
            };
            toks.push(Token::Number(n));
            i = j;
        } else if c.is_ascii_alphabetic() || c == b'_' {
            let mut j = i;
            while j < bytes.len() && (bytes[j].is_ascii_alphanumeric() || bytes[j] == b'_') {
                j += 1;
            }
            toks.push(Token::Name(src[i..j].to_string()));
            i = j;
        } else if c == b'"' {
            let Some(end) = src[i + 1..].find('"') else {
                return Err("open quote".to_string());
            };
            toks.push(Token::Quoted(src[i + 1..i + 1 + end].to_string()));
            i += end + 2;
        } else if b"+-*/&(),:<>=".contains(&c) {
            toks.push(Token::Symbol(char::from(c)));
            i += 1;
        } else {
            return Err(format!("unexpected {}", char::from(c)));
        }
    }
    toks.push(Token::End);
    Ok(toks)
}
