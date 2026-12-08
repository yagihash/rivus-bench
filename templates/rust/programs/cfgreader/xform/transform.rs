// transform: rename a key, give a missing key its default, and merge an overlay over a base.
use crate::parse_config::{Config, Entry, Val};

/// rename gives the entries called from the name to.
pub fn rename(c: &mut Config, from: &str, to: &str) {
    {{probe}}
    for e in c.entries.iter_mut() {
        if e.name == from {
            e.name = to.to_string();
        }
    }
}

/// default adds the entry with the value when c has none of that name.
pub fn default(c: &mut Config, name: &str, val: Val) {
    {{probe}}
    if !c.has(name) {
        c.entries.push(Entry { name: name.to_string(), val });
    }
}

/// merge puts every entry of over into base: a name base has gets the new value, the others are added in the order of over.
pub fn merge(base: &mut Config, over: Config) {
    {{probe}}
    for e in over.entries {
        let mut at = None;
        for (i, b) in base.entries.iter().enumerate() {
            if b.name == e.name {
                at = Some(i);
                break;
            }
        }
        match at {
            Some(i) => base.entries[i].val = e.val,
            None => base.entries.push(e),
        }
    }
}

/// legacy says whether a config of a version before 0 is read: such a config has its mode ignored.
pub fn legacy(c: &Config) -> bool {
    {{probe}}
    c.int("ver") < 0
}
