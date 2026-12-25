// market: the books of all symbols, and the resting orders by account and reference.
use crate::book::{position, Book, OrderRef};
use std::collections::BTreeMap;
use std::rc::Rc;

/// Market holds the books of all symbols and finds a resting order as its owner names it.
pub struct Market {
    books: BTreeMap<String, Book>,
    index: BTreeMap<(String, String), OrderRef>,
    open: Vec<OrderRef>,
}

impl Market {
    pub fn new() -> Market {
        {{probe}}
        Market { books: BTreeMap::new(), index: BTreeMap::new(), open: Vec::new() }
    }

    /// book returns the book of the symbol, and makes it when the symbol is new.
    pub fn book(&mut self, symbol: &str) -> &mut Book {
        {{probe}}
        self.books.entry(symbol.to_string()).or_insert(Book::new())
    }

    pub fn find(&self, account: &str, reference: &str) -> Option<OrderRef> {
        {{probe}}
        self.index.get(&(account.to_string(), reference.to_string())).cloned()
    }

    /// rest puts an order on the book of its symbol.
    pub fn rest(&mut self, order: OrderRef) {
        {{probe}}
        let (key, symbol) = {
            let o = order.borrow();
            ((o.account.clone(), o.reference.clone()), o.symbol.clone())
        };
        {{layer "idx"}}self.index.insert(key, Rc::clone(&order));
        {{layer "opn"}}self.open.push(Rc::clone(&order));
        self.book(&symbol).{{layer "badd"}}add(order);
    }

    /// pull takes a resting order off its book.
    pub fn pull(&mut self, order: &OrderRef) {
        {{probe}}
        let (key, symbol) = {
            let o = order.borrow();
            ((o.account.clone(), o.reference.clone()), o.symbol.clone())
        };
        self.index.remove(&key);
        if let Some(i) = position(self.open.iter(), order) {
            self.open.remove(i);
        }
        self.book(&symbol).remove(order);
    }

    /// of returns the resting orders of the account, oldest first.
    pub fn of(&self, account: &str) -> Vec<OrderRef> {
        {{probe}}
        let mut mine = Vec::new();
        for o in &self.open {
            if o.borrow().account == account {
                {{layer "own"}}mine.push(Rc::clone(o));
            }
        }
        mine
    }
}
