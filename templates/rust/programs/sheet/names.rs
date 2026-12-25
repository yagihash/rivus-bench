// names: the names that a user gives to ranges of cells.
use crate::cell::Range;

struct Entry {
    name: String,
    area: Range,
}

/// Table lists the named ranges in the order they were first defined.
pub struct Table {
    entries: Vec<Entry>,
}

impl Table {
    pub fn new() -> Table {
        {{probe}}
        Table { entries: Vec::new() }
    }

    /// define gives a name to a range, and replaces the range of a name that is taken.
    pub fn define(&mut self, name: &str, area: Range) {
        {{probe}}
        for entry in &mut self.entries {
            if entry.name == name {
                entry.area = area;
                return;
            }
        }
        {{layer "nadd"}}self.entries.push(Entry { name: name.to_string(), area });
    }

    /// formula is the formula that applies a function to the named range.
    pub fn formula(&self, function: &str, name: &str) -> Option<String> {
        {{probe}}
        for entry in &self.entries {
            if entry.name == name {
                return Some(format!("={function}({}:{})", entry.area.from.name(), entry.area.to.name()));
            }
        }
        None
    }

    /// list describes each name on a line of its own.
    pub fn list(&self) -> String {
        {{probe}}
        let mut lines = Vec::new();
        for entry in &self.entries {
            lines.push(format!("{} = {}:{}", entry.name, entry.area.from.name(), entry.area.to.name()));
        }
        lines.join("\n")
    }
}
