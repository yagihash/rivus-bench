// format: shows values in a chosen style, which each column of a table can have.
use crate::value::Value;
use std::collections::BTreeMap;

/// Style shows a value.
pub trait Style {
    fn apply(&self, value: &Value) -> String;
}

/// Plain shows a value as it is.
pub struct Plain;

/// Money shows a number with a currency symbol and groups of three digits.
pub struct Money {
    pub symbol: String,
}

impl Style for Plain {
    fn apply(&self, value: &Value) -> String {
        {{probe}}
        value.show()
    }
}

/// Anything but a number is shown as it is.
impl Style for Money {
    fn apply(&self, value: &Value) -> String {
        {{probe}}
        match value {
            Value::Number(n) => format!("{}{}", self.symbol, group(*n)),
            _ => value.show(),
        }
    }
}

fn group(n: i64) -> String {
    {{probe}}
    let mut digits = n.unsigned_abs().to_string();
    let mut i = digits.len();
    while i > 3 {
        i -= 3;
        digits.insert(i, ',');
    }
    if n < 0 {
        digits.insert(0, '-');
    }
    digits
}

/// Table holds the style of each column that has one.
pub struct Table {
    columns: BTreeMap<usize, Box<dyn Style>>,
}

impl Table {
    pub fn new() -> Table {
        {{probe}}
        Table { columns: BTreeMap::new() }
    }

    /// set chooses the style of a column.
    pub fn set(&mut self, col: usize, style: Box<dyn Style>) {
        {{probe}}
        {{layer "tset"}}self.columns.insert(col, style);
    }

    /// show shows a value of the column.
    pub fn show(&self, col: usize, value: &Value) -> String {
        {{probe}}
        let style: &dyn Style = match self.columns.get(&col) {
            Some(style) => style.as_ref(),
            None => &Plain,
        };
        style.{{layer "tapply"}}apply(value)
    }
}
