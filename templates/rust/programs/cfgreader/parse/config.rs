// config: what the parser makes of the tokens. A Config is looked up by "section.key" with `[]`.
use std::fmt;
use std::ops::Index;

/// Val is the value of a key.
#[derive(Clone)]
pub enum Val {
    Int(i64),
    Text(String),
}

impl fmt::Display for Val {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        {{probe}}
        match self {
            Val::Int(n) => write!(f, "{}", n),
            Val::Text(s) => write!(f, "{}", s),
        }
    }
}

/// Entry is one `key = value` line with the section it is in.
#[derive(Clone)]
pub struct Entry {
    pub name: String,
    pub val: Val,
}

/// Config is the entries of a text in the order they were written.
#[derive(Default)]
pub struct Config {
    pub entries: Vec<Entry>,
}

/// The keys that the emitter and the entry look up by `[]`.
pub const ADDR: &str = "net.addr";
pub const MODE: &str = "net.mode";

static MISSING: Val = Val::Int(0);

impl Index<&str> for Config {
    type Output = Val;

    /// index returns the value of the first entry with the name, and a zero for a missing one.
    fn index(&self, name: &str) -> &Val {
        {{probe}}
        for e in &self.entries {
            if e.name == name {
                return &e.val;
            }
        }
        &MISSING
    }
}

impl Config {
    pub fn has(&self, name: &str) -> bool {
        {{probe}}
        for e in &self.entries {
            if e.name == name {
                return true;
            }
        }
        false
    }

    /// int is the value of the name as a number: a text is 0.
    pub fn int(&self, name: &str) -> i64 {
        {{probe}}
        match &self[name] {
            Val::Int(n) => *n,
            Val::Text(_) => 0,
        }
    }
}
