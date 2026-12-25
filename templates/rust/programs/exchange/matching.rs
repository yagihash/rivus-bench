// matching: crosses an incoming order against the other side of its book, best price first and oldest first.
use crate::book::{Order, OrderRef, Side};
use crate::market::Market;
use std::rc::Rc;

/// Trade is one match of an incoming order with a resting one, at the price of the resting one.
pub struct Trade {
    pub symbol: String,
    pub price: i64,
    pub qty: i64,
    pub maker: OrderRef,
    pub taker: OrderRef,
    pub maker_state: &'static str,
    pub taker_state: &'static str,
}

impl Trade {
    /// buyer returns the order of the trade that bought.
    pub fn buyer(&self) -> &OrderRef {
        {{probe}}
        match self.taker.borrow().side {
            Side::Buy => &self.taker,
            Side::Sell => &self.maker,
        }
    }

    /// seller returns the order of the trade that sold.
    pub fn seller(&self) -> &OrderRef {
        {{probe}}
        match self.taker.borrow().side {
            Side::Buy => &self.maker,
            Side::Sell => &self.taker,
        }
    }
}

/// cross trades the taker against the other side for as long as the prices allow, and takes filled orders off.
pub fn cross(market: &mut Market, taker: &OrderRef) -> Vec<Trade> {
    {{probe}}
    let (side, symbol) = {
        let t = taker.borrow();
        let side = match t.side {
            Side::Buy => Side::Sell,
            Side::Sell => Side::Buy,
        };
        (side, t.symbol.clone())
    };
    let mut trades = Vec::new();
    while taker.borrow().qty > 0 {
        let Some(maker) = market.book(&symbol).{{layer "top"}}best(side) else {
            break;
        };
        if !crosses(&taker.borrow(), &maker.borrow()) {
            break;
        }
        let qty = taker.borrow().qty.min(maker.borrow().qty);
        {{layer "tkf"}}fill(&mut taker.borrow_mut(), qty);
        {{layer "mkf"}}fill(&mut maker.borrow_mut(), qty);
        let price = maker.borrow().price;
        let maker_state = {{layer "mst"}}state(&maker.borrow());
        let taker_state = {{layer "tst"}}state(&taker.borrow());
        {{layer "trd"}}trades.push(Trade { symbol: symbol.clone(), price, qty, maker: Rc::clone(&maker), taker: Rc::clone(taker), maker_state, taker_state });
        if maker.borrow().qty == 0 {
            market.pull(&maker);
        }
    }
    trades
}

fn crosses(taker: &Order, maker: &Order) -> bool {
    {{probe}}
    match taker.side {
        Side::Buy => maker.price <= taker.price,
        Side::Sell => maker.price >= taker.price,
    }
}

fn fill(o: &mut Order, qty: i64) {
    {{probe}}
    o.qty -= qty;
    o.filled += qty;
}

fn state(o: &Order) -> &'static str {
    {{probe}}
    if o.qty == 0 {
        "filled"
    } else if o.filled > 0 {
        "partial"
    } else {
        "open"
    }
}
