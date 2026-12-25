// gateway: takes the byte stream of the members, checks each request and keeps the books.
use crate::account::{Account, AccountRef, Registry, PROFESSIONAL, RETAIL};
use crate::book::{Order, OrderRef, Side};
use crate::frame::Reframer;
use crate::ledger::{Entry, Ledger};
use crate::market::Market;
use crate::matching::{cross, Trade};
use crate::message::{parse_cancel, parse_cancel_all, parse_close, parse_depth, parse_exposure, parse_modify, parse_new, parse_open};
use crate::message::{Cancel, CancelAll, Close, Depth, Exposure, Message, Modify, NewOrder, Open, Tier};
use crate::message::{T_CANCEL, T_CANCEL_ALL, T_CLOSE, T_DEPTH, T_EXPOSURE, T_MODIFY, T_NEW, T_OPEN};
use crate::reply::{Ack, Fill, Level, Reject};
use crate::settle::net;
use crate::tape::Tape;
use std::cell::RefCell;
use std::collections::BTreeMap;
use std::rc::Rc;

/// Out is what the gateway writes: replies to the members, the blotter of accepted orders, the audit trail, the exposure report,
/// the journal of the ledger, the tape and the settlement file.
pub trait Out {
    fn send(&mut self, frame: &[u8]);
    fn blot(&mut self, o: &Order);
    fn audit(&mut self, line: &str);
    fn exposure(&mut self, line: &str);
    fn post(&mut self, e: &Entry);
    fn print(&mut self, line: &str);
    fn settle(&mut self, line: &str);
}

/// Route parses the body of one kind of request and serves it, and says whether the body was whole.
type Route = Rc<dyn Fn(&mut Gateway<'_>, &[u8]) -> bool>;

/// Gateway is one session of the order gateway.
pub struct Gateway<'a> {
    stream: Reframer,
    accounts: Registry,
    market: Market,
    ledger: Ledger,
    tape: Tape,
    out: &'a mut dyn Out,
    routes: BTreeMap<u8, Route>,
    last_id: i64,
}

impl<'a> Gateway<'a> {
    pub fn new(out: &'a mut dyn Out) -> Gateway<'a> {
        
        let routes = Gateway::routes();
        Gateway { stream: Reframer::new(), accounts: Registry::new(), market: Market::new(), ledger: Ledger::new(), tape: Tape::new(), out, routes, last_id: 0 }
    }

    fn routes() -> BTreeMap<u8, Route> {
        
        let mut routes: BTreeMap<u8, Route> = BTreeMap::new();
        routes.insert(T_OPEN, Rc::new(|g: &mut Gateway<'_>, body: &[u8]| {
            
            match parse_open(body) {
                Some(m) => {
                    g.open(m);
                    true
                }
                None => false,
            }
        }));
        routes.insert(T_NEW, Rc::new(|g: &mut Gateway<'_>, body: &[u8]| {
            
            match parse_new(body) {
                Some(m) => {
                    g.enter(m);
                    true
                }
                None => false,
            }
        }));
        routes.insert(T_MODIFY, Rc::new(|g: &mut Gateway<'_>, body: &[u8]| {
            
            match parse_modify(body) {
                Some(m) => {
                    g.modify(m);
                    true
                }
                None => false,
            }
        }));
        routes.insert(T_CANCEL, Rc::new(|g: &mut Gateway<'_>, body: &[u8]| {
            
            match parse_cancel(body) {
                Some(m) => {
                    g.cancel(m);
                    true
                }
                None => false,
            }
        }));
        routes.insert(T_CANCEL_ALL, Rc::new(|g: &mut Gateway<'_>, body: &[u8]| {
            
            match parse_cancel_all(body) {
                Some(m) => {
                    g.cancel_all(m);
                    true
                }
                None => false,
            }
        }));
        routes.insert(T_DEPTH, Rc::new(|g: &mut Gateway<'_>, body: &[u8]| {
            
            match parse_depth(body) {
                Some(m) => {
                    g.depth(m);
                    true
                }
                None => false,
            }
        }));
        routes.insert(T_EXPOSURE, Rc::new(|g: &mut Gateway<'_>, body: &[u8]| {
            
            match parse_exposure(body) {
                Some(m) => {
                    g.exposure(m);
                    true
                }
                None => false,
            }
        }));
        routes.insert(T_CLOSE, Rc::new(|g: &mut Gateway<'_>, body: &[u8]| {
            
            match parse_close(body) {
                Some(m) => {
                    g.close_day(m);
                    true
                }
                None => false,
            }
        }));
        routes
    }

    /// receive takes the next chunk of the stream and serves the requests that are whole now.
    pub fn receive(&mut self, chunk: &[u8]) {
        
        for f in self.stream.feed(chunk) {
            let served = match self.routes.get(&f.kind) {
                Some(route) => {
                    let route = Rc::clone(route);
                    route(self, &f.body)
                }
                None => false,
            };
            if !served {
                self.reject("", "bad frame");
            }
        }
    }

    fn reply(&mut self, m: &dyn Message) {
        
        let bytes = m.encode();
        self.out.send(&bytes);
    }

    fn reject(&mut self, reference: &str, text: &str) {
        
        self.reply(&Reject { reference: reference.to_string(), text: text.to_string() });
    }

    fn ack(&mut self, order: &OrderRef) {
        
        let o = order.borrow();
        self.reply(&Ack { reference: o.reference.clone(), id: o.id, qty: o.qty, price: o.price });
    }

    fn open(&mut self, m: Open) {
        
        let limits = match m.tier {
            Tier::Retail => RETAIL,
            Tier::Professional => PROFESSIONAL,
        };
        let added = self.accounts.add(Account { id: m.account.clone(), owner: m.owner, limits, open: 0 });
        if !added {
            self.reject(&m.account, "account exists");
        }
    }

    /// permit says whether the account may have an order of this size and price, and tells the member why not.
    fn permit(&mut self, a: &AccountRef, reference: &str, qty: i64, price: i64) -> bool {
        
        if let Err(e) = self.accounts.check(&a.borrow(), qty, price) {
            let why = e.message();
            self.reject(reference, &why);
            return false;
        }
        true
    }

    /// place puts a permitted order on its book and counts it as open.
    fn place(&mut self, a: &AccountRef, order: OrderRef) {
        
        {
            let o = order.borrow();
            a.borrow_mut().open += o.qty * o.price;
        }
        self.market.rest(order);
    }

    fn enter(&mut self, m: NewOrder) {
        
        let Some(a) = self.accounts.find(&m.account) else {
            self.reject(&m.reference, &format!("unknown account {}", m.account));
            return;
        };
        if self.market.find(&m.account, &m.reference).is_some() {
            self.reject(&m.reference, &format!("duplicate {}", m.reference));
            return;
        }
        if !self.permit(&a, &m.reference, m.qty, m.price) {
            return;
        }
        self.last_id += 1;
        let order = Rc::new(RefCell::new(Order { id: self.last_id, reference: m.reference, account: m.account, symbol: m.symbol, side: m.side, qty: m.qty, price: m.price, note: m.note, filled: 0 }));
        let trades = cross(&mut self.market, &order);
        self.clear(trades);
        if order.borrow().qty > 0 {
            self.place(&a, Rc::clone(&order));
        }
        self.ack(&order);
        self.out.blot(&order.borrow());
    }

    /// modify keeps the place of an order in its queue when only its quantity goes down; any other change sends it to the back of the
    /// queue of its price.
    fn modify(&mut self, m: Modify) {
        
        let Some(order) = self.market.find(&m.account, &m.reference) else {
            self.reject(&m.reference, &format!("no order {}", m.reference));
            return;
        };
        let Some(a) = self.accounts.find(&m.account) else {
            return;
        };
        let (qty, price) = {
            let o = order.borrow();
            (o.qty, o.price)
        };
        if m.price == price && m.qty > 0 && m.qty <= qty {
            a.borrow_mut().open -= (qty - m.qty) * price;
            order.borrow_mut().qty = m.qty;
            self.ack(&order);
            return;
        }
        let held = qty * price;
        a.borrow_mut().open -= held;
        let allowed = self.permit(&a, &m.reference, m.qty, m.price);
        a.borrow_mut().open += held;
        if !allowed {
            return;
        }
        self.withdraw(&a, &order);
        let changed = {
            let o = order.borrow();
            Rc::new(RefCell::new(Order { id: o.id, reference: o.reference.clone(), account: o.account.clone(), symbol: o.symbol.clone(), side: o.side, qty: m.qty, price: m.price, note: o.note.clone(), filled: o.filled }))
        };
        let trades = cross(&mut self.market, &changed);
        self.clear(trades);
        if changed.borrow().qty > 0 {
            self.place(&a, Rc::clone(&changed));
        }
        self.ack(&changed);
    }

    fn withdraw(&mut self, a: &AccountRef, order: &OrderRef) {
        
        self.market.pull(order);
        let o = order.borrow();
        a.borrow_mut().open -= o.qty * o.price;
    }

    fn cancel(&mut self, m: Cancel) {
        
        let Some(order) = self.market.find(&m.account, &m.reference) else {
            self.reject(&m.reference, &format!("no order {}", m.reference));
            return;
        };
        let Some(a) = self.accounts.find(&m.account) else {
            return;
        };
        self.withdraw(&a, &order);
        self.ack(&order);
        let o = order.borrow();
        let line = format!("cancel {} {}", o.account, o.reference);
        self.out.audit(&line);
    }

    fn cancel_all(&mut self, m: CancelAll) {
        
        let Some(a) = self.accounts.find(&m.account) else {
            self.reject("", &format!("unknown account {}", m.account));
            return;
        };
        for order in self.market.of(&m.account) {
            self.withdraw(&a, &order);
            let o = order.borrow();
            let line = format!("mass cancel {} {}", o.reference, o.note);
            self.out.audit(&line);
        }
    }

    fn depth(&mut self, m: Depth) {
        
        for side in [Side::Buy, Side::Sell] {
            let quotes = self.market.book(&m.symbol).depth(side, m.levels);
            for q in quotes {
                self.reply(&Level { side, price: q.price, qty: q.qty, orders: q.orders });
            }
        }
    }

    fn exposure(&mut self, m: Exposure) {
        
        let Some(a) = self.accounts.find(&m.account) else {
            self.reject("", &format!("unknown account {}", m.account));
            return;
        };
        let a = a.borrow();
        let line = format!("{} {}", a.owner, a.open);
        self.out.exposure(&line);
    }

    /// clear does what follows from the trades: the maker has less open, both sides are told, the ledger is posted and the trade is
    /// printed.
    fn clear(&mut self, trades: Vec<Trade>) {
        
        for t in trades {
            if let Some(maker) = self.accounts.find(&t.maker.borrow().account) {
                maker.borrow_mut().open -= t.qty * t.price;
            }
            self.fill(&t.maker.borrow().reference, t.maker_state, t.price, t.qty);
            self.fill(&t.taker.borrow().reference, t.taker_state, t.price, t.qty);
            let entries = self.ledger.record(&t.buyer().borrow(), &t.seller().borrow(), t.price, t.qty);
            for e in entries {
                self.out.post(&e);
            }
            let line = self.tape.add(&t.symbol, t.price, t.qty);
            self.out.print(&line);
        }
    }

    fn fill(&mut self, reference: &str, state: &str, price: i64, qty: i64) {
        
        self.reply(&Fill { reference: reference.to_string(), state: state.to_string(), price, qty });
    }

    /// close_day writes the settlement file.
    fn close_day(&mut self, m: Close) {
        
        for s in net(&self.ledger, &self.tape) {
            self.out.settle(&s.line(&m.day));
        }
    }
}
