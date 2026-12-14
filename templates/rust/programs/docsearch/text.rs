// text: turns the text of a field into terms: a tokenizer, a stop list and the analyzers that normalise a token. The analyzers are three
// types behind one trait, and analyzer_for chooses one by its name. The corpus is ASCII, so a byte, a char and a UTF-16 unit count the same
// here: the letter test and the suffix lengths of Stem need no more.

/// Analyzer normalises tokens, and remembers the ones it has produced: its vocabulary, which the index writes to the snapshot and the
/// suggestions list.
pub trait Analyzer {
    fn apply(&mut self, tok: &str) -> String;
    fn vocab(&self) -> &[String];
}

/// Lower keeps the token as it is, in lower case.
pub struct Lower {
    seen: Vec<String>,
}

/// Fold lower-cases and strips the accents of a token.
pub struct Fold {
    seen: Vec<String>,
}

/// Stem lower-cases a token and cuts a plural or an -ing ending.
pub struct Stem {
    seen: Vec<String>,
}

impl Analyzer for Lower {
    fn apply(&mut self, tok: &str) -> String {
        {{probe}}
        let t = tok.to_lowercase();
        {{layer "alo"}}self.seen.push(t.clone());
        t
    }

    fn vocab(&self) -> &[String] {
        {{probe}}
        &self.seen
    }
}

impl Analyzer for Fold {
    fn apply(&mut self, tok: &str) -> String {
        {{probe}}
        let mut t = String::new();
        for c in tok.to_lowercase().chars() {
            t.push(match c {
                'é' | 'è' => 'e',
                'ü' => 'u',
                'ö' => 'o',
                'ñ' => 'n',
                c => c,
            });
        }
        {{layer "afo"}}self.seen.push(t.clone());
        t
    }

    fn vocab(&self) -> &[String] {
        {{probe}}
        &self.seen
    }
}

impl Analyzer for Stem {
    fn apply(&mut self, tok: &str) -> String {
        {{probe}}
        let mut t = tok.to_lowercase();
        for suf in ["ing", "es", "s"] {
            if t.len() > suf.len() + 2 && t.ends_with(suf) {
                t.truncate(t.len() - suf.len());
                break;
            }
        }
        {{layer "ast"}}self.seen.push(t.clone());
        t
    }

    fn vocab(&self) -> &[String] {
        {{probe}}
        &self.seen
    }
}

/// analyzer_for is the analyzer called name; an unknown name gets Lower.
pub fn analyzer_for(name: &str) -> Box<dyn Analyzer> {
    {{probe}}
    match name {
        "stem" => Box::new(Stem { seen: Vec::new() }),
        "fold" => Box::new(Fold { seen: Vec::new() }),
        _ => Box::new(Lower { seen: Vec::new() }),
    }
}

const STOP: [&str; 6] = ["a", "an", "and", "of", "the", "to"];

/// tokens splits s into words: letters, digits and hyphens stay inside a word.
pub fn tokens(s: &str) -> Vec<String> {
    {{probe}}
    let mut out = Vec::new();
    let mut word = String::new();
    for c in s.chars() {
        if c.is_alphanumeric() || c == '-' {
            word.push(c);
        } else if !word.is_empty() {
            out.push(std::mem::take(&mut word));
        }
    }
    if !word.is_empty() {
        out.push(word);
    }
    out
}

/// Term is an analysed token and the position that it had in the text.
pub struct Term {
    pub text: String,
    pub pos: usize,
}

/// analyze tokenizes s, applies a to each token and drops the stop words. A dropped word still counts in the positions, as phrase queries
/// need.
pub fn analyze(a: &mut dyn Analyzer, s: &str) -> Vec<Term> {
    {{probe}}
    let mut out = Vec::new();
    for (i, tok) in tokens(s).iter().enumerate() {
        let t = a.{{layer "an"}}apply(tok);
        if !STOP.contains(&t.as_str()) {
            out.push(Term { text: t, pos: i });
        }
    }
    out
}
