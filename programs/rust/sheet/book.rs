// book: the sheet itself, with the cells, what was typed in them, their values and the changes made to them.
use crate::calc::{self, Cells};
use crate::cell::Ref;
use crate::formula::Node;
use crate::graph::Graph;
use crate::parse::parse;
use crate::value::Value;
use std::collections::BTreeMap;

struct Slot {
    input: String,
    node: Node,
    value: Value,
}

/// Change records that a cell shows something else than before.
pub struct Change {
    pub at: Ref,
    pub before: String,
    pub after: String,
}

/// Book is one sheet of cells.
pub struct Book {
    slots: BTreeMap<Ref, Slot>,
    deps: Graph,
    changes: Vec<Change>,
}

impl Book {
    pub fn new() -> Book {
        
        Book { slots: BTreeMap::new(), deps: Graph::new(), changes: Vec::new() }
    }

    /// set types an input into the cell of the given name.
    pub fn set(&mut self, name: &str, input: &str) -> Result<(), String> {
        
        let Some(at) = Ref::parse(name) else {
            return Err(format!("no cell {name}"));
        };
        let node = match read(input) {
            Ok(node) => node,
            Err(reason) => return Err(format!("cannot read {input} in {}: {reason}", at.name())),
        };
        let reads = node.refs();
        if self.deps.cycle(at, &reads) {
            return Err(format!("cycle at {}", at.name()));
        }
        self.put(at, input, node);
        self.deps.set(at, reads);
        self.recalc(at);
        Ok(())
    }

    /// clear empties a cell and computes its readers again.
    pub fn clear(&mut self, at: Ref) {
        
        self.put(at, "", Node::Lit(Value::Empty));
        self.deps.set(at, Vec::new());
        self.recalc(at);
    }

    fn put(&mut self, at: Ref, input: &str, node: Node) {
        
        match self.slots.get_mut(&at) {
            Some(slot) => {
                slot.input = input.to_string();
                slot.node = node;
            }
            None => {
                self.slots.insert(at, Slot { input: input.to_string(), node, value: Value::Empty });
            }
        }
    }

    fn recalc(&mut self, at: Ref) {
        
        for r in self.deps.order(at) {
            let Some(slot) = self.slots.get(&r) else {
                continue;
            };
            let before = slot.value.show();
            let value = calc::eval(&slot.node, self);
            let after = value.show();
            if after != before {
                self.changes.push(Change { at: r, before, after });
            }
            if let Some(slot) = self.slots.get_mut(&r) {
                slot.value = value;
            }
        }
    }

    /// input is what was typed in a cell.
    pub fn input(&self, r: Ref) -> &str {
        
        match self.slots.get(&r) {
            Some(slot) => &slot.input,
            None => "",
        }
    }

    /// changes lists the changes in the order they were made.
    pub fn changes(&self) -> &[Change] {
        
        &self.changes
    }
}

/// An untouched cell is empty.
impl Cells for Book {
    fn at(&self, r: Ref) -> Value {
        
        match self.slots.get(&r) {
            Some(slot) => slot.value.clone(),
            None => Value::Empty,
        }
    }
}

fn read(input: &str) -> Result<Node, String> {
    
    if let Some(formula) = input.strip_prefix('=') {
        return parse(formula);
    }
    match input.parse() {
        Ok(n) => Ok(Node::Lit(Value::num(n))),
        Err(_) => Ok(Node::Lit(Value::text(input))),
    }
}
