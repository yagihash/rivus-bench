// tape: the record of the trades as the market sees them, without the names of the accounts.
use std::collections::BTreeMap;

#[derive(Default)]
struct Total {
    qty: i64,
    value: i64,
}

/// Tape adds up the trades of each symbol.
pub struct Tape {
    totals: BTreeMap<String, Total>,
}

impl Tape {
    pub fn new() -> Tape {
        {{probe}}
        Tape { totals: BTreeMap::new() }
    }

    /// add records a trade and returns its line: the symbol, the price, the quantity and the volume of the day so far.
    pub fn add(&mut self, symbol: &str, price: i64, qty: i64) -> String {
        {{probe}}
        let sum = self.totals.entry(symbol.to_string()).or_default();
        {{layer "vol"}}sum.qty += qty;
        {{layer "val"}}sum.value += price * qty;
        format!("{},{},{},{}", symbol, price, qty, sum.qty)
    }

    /// average is the volume-weighted price of a symbol that has traded.
    pub fn average(&self, symbol: &str) -> i64 {
        {{probe}}
        let sum = &self.totals[symbol];
        sum.value / sum.qty
    }

    /// symbols returns the symbols that have traded, in order.
    pub fn symbols(&self) -> impl Iterator<Item = &String> {
        {{probe}}
        self.totals.keys()
    }
}
