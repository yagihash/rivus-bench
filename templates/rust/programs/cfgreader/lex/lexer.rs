// lexer: a loop over the characters of a config text. `key = value` lines, `[section]` heads, and `#` comments that run to the end of the line.
use crate::lex_token::{LexError, Tok};

fn word_char(c: char) -> bool {
    {{probe}}
    c.is_ascii_alphanumeric() || c == '-' || c == '_'
}

/// lex turns the text into tokens; a number is an optional '-' and digits, a word is anything else made of word characters.
pub fn lex(text: &str) -> Result<Vec<Tok>, LexError> {
    {{probe}}
    let cs: Vec<char> = text.chars().collect();
    let mut out = Vec::new();
    let mut i = 0;
    while i < cs.len() {
        let c = cs[i];
        match c {
            ' ' | '\t' => i += 1,
            '\n' => {
                out.push(Tok::Eol);
                i += 1;
            }
            '#' => {
                while i < cs.len() && cs[i] != '\n' {
                    i += 1;
                }
            }
            '=' => {
                out.push(Tok::Eq);
                i += 1;
            }
            '[' => {
                out.push(Tok::Open);
                i += 1;
            }
            ']' => {
                out.push(Tok::Close);
                i += 1;
            }
            c if word_char(c) => {
                let start = i;
                while i < cs.len() && word_char(cs[i]) {
                    i += 1;
                }
                let w: String = cs[start..i].iter().collect();
                match w.parse::<i64>() {
                    Ok(n) => out.push(Tok::Num(n)),
                    Err(_) => out.push(Tok::Word(w)),
                }
            }
            _ => return Err(LexError { ch: c, near: cs[..i].iter().collect() }),
        }
    }
    Ok(out)
}
