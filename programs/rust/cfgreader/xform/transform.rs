// transform: rename a key, give a missing key its default, and merge an overlay over a base.
use crate::parse_config::{Config, Entry, Val};
use std::collections::BTreeMap;

/// rename gives the entries called from the name to.
pub fn rename(c: &mut Config, from: &str, to: &str) {
    
    for e in c.entries.iter_mut() {
        if e.name == from {
            e.name = to.to_string();
        }
    }
}

/// default adds the entry with the value when c has none of that name.
pub fn default(c: &mut Config, name: &str, val: Val) {
    
    if !c.has(name) {
        c.entries.push(Entry { name: name.to_string(), val });
    }
}

/// merge puts every entry of over into base: a name base has gets the new value, the others are added in the order of over.
pub fn merge(base: &mut Config, over: Config) {
    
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
    
    c.int("ver") < 0
}

/// Item is an entry of an item table: its value and the note beside it.
#[derive(Clone)]
pub struct Item {
    pub val: String,
    pub note: String,
}

/// overlay copies the items of base into a new table, and then extends it with those of top.
pub fn overlay(base: &BTreeMap<String, Item>, top: &BTreeMap<String, Item>) -> BTreeMap<String, Item> {
    
    let mut out = base.clone();
    out.extend(top.clone());
    out
}

/// find_item searches the table for a key, one entry after the other; no such key gives an empty item.
pub fn find_item(items: &BTreeMap<String, Item>, key: &str) -> Item {
    
    for (k, v) in items.iter() {
        if k == key {
            return v.clone();
        }
    }
    Item { val: String::new(), note: String::new() }
}
