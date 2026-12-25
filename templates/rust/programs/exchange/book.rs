// book: the order book of one symbol, with price levels that are each a queue in the order of arrival.
use std::cell::RefCell;
use std::collections::{BTreeMap, VecDeque};
use std::rc::Rc;

/// Side is one of the two sides of a book.
#[derive(Clone, Copy)]
pub enum Side {
    Buy,
    Sell,
}

impl Side {
    pub fn code(self) -> u8 {
        {{probe}}
        match self {
            Side::Buy => b'B',
            Side::Sell => b'S',
        }
    }

    pub fn from_code(c: u8) -> Side {
        {{probe}}
        match c {
            b'B' => Side::Buy,
            _ => Side::Sell,
        }
    }
}

/// Order is a resting limit order.
pub struct Order {
    pub id: i64,
    pub reference: String,
    pub account: String,
    pub symbol: String,
    pub side: Side,
    pub qty: i64,
    pub price: i64,
    pub note: String,
    /// filled is how much of the order has traded; qty is what is left of it.
    pub filled: i64,
}

pub type OrderRef = Rc<RefCell<Order>>;

/// Quote is what a price level shows: its price, the quantity in it and how many orders make it up.
pub struct Quote {
    pub price: i64,
    pub qty: i64,
    pub orders: i64,
}

type Levels = BTreeMap<i64, VecDeque<OrderRef>>;

/// position finds the very order, not one that looks like it.
pub fn position<'a>(orders: impl Iterator<Item = &'a OrderRef>, order: &OrderRef) -> Option<usize> {
    {{probe}}
    for (i, o) in orders.enumerate() {
        if Rc::ptr_eq(o, order) {
            return Some(i);
        }
    }
    None
}

/// Book holds the two sides of one symbol.
pub struct Book {
    bids: Levels,
    asks: Levels,
}

impl Book {
    pub fn new() -> Book {
        {{probe}}
        Book { bids: BTreeMap::new(), asks: BTreeMap::new() }
    }

    fn levels(&mut self, side: Side) -> &mut Levels {
        {{probe}}
        match side {
            Side::Buy => &mut self.bids,
            Side::Sell => &mut self.asks,
        }
    }

    /// add puts the order at the end of the queue of its price.
    pub fn add(&mut self, order: OrderRef) {
        {{probe}}
        let (side, price) = {
            let o = order.borrow();
            (o.side, o.price)
        };
        {{layer "lvn"}}let queue = self.levels(side).entry(price).or_default();
        {{layer "que"}}queue.push_back(order);
    }

    /// remove takes the order off its queue, and drops a level that becomes empty.
    pub fn remove(&mut self, order: &OrderRef) {
        {{probe}}
        let (side, price) = {
            let o = order.borrow();
            (o.side, o.price)
        };
        let levels = self.levels(side);
        if let Some(queue) = levels.get_mut(&price) {
            if let Some(i) = position(queue.iter(), order) {
                queue.remove(i);
            }
            if queue.is_empty() {
                levels.remove(&price);
            }
        }
    }

    /// best returns the order of a side that trades first, and None when the side is empty.
    pub fn best(&mut self, side: Side) -> Option<OrderRef> {
        {{probe}}
        let levels = self.levels(side);
        let queue = match side {
            Side::Buy => levels.values().next_back(),
            Side::Sell => levels.values().next(),
        };
        queue?.front().cloned()
    }

    /// depth returns up to n levels of a side, best first.
    pub fn depth(&mut self, side: Side, n: i64) -> Vec<Quote> {
        {{probe}}
        let levels = self.levels(side);
        let mut best: Vec<(&i64, &VecDeque<OrderRef>)> = levels.iter().collect();
        if let Side::Buy = side {
            best.reverse();
        }
        let mut quotes = Vec::new();
        for (&price, queue) in best {
            if quotes.len() as i64 == n {
                break;
            }
            let mut q = Quote { price, qty: 0, orders: queue.len() as i64 };
            for o in queue {
                {{layer "sum"}}q.qty += o.borrow().qty;
            }
            {{layer "qts"}}quotes.push(q);
        }
        quotes
    }
}
