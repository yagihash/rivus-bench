// message: the requests that go to the gateway. The type bytes of requests are capitals; small letters come back.
use crate::book::Side;
use crate::frame::{Decoder, Encoder};

pub const T_OPEN: u8 = b'O';
pub const T_NEW: u8 = b'N';
pub const T_MODIFY: u8 = b'M';
pub const T_CANCEL: u8 = b'C';
pub const T_CANCEL_ALL: u8 = b'K';
pub const T_DEPTH: u8 = b'D';
pub const T_EXPOSURE: u8 = b'E';
pub const T_CLOSE: u8 = b'Z';

const W_ACCOUNT: usize = 8;
const W_OWNER: usize = 16;
pub const W_REF: usize = 12;
const W_SYMBOL: usize = 8;
const W_NOTE: usize = 16;
const W_DAY: usize = 12;

/// Message is anything that can be put on the wire.
pub trait Message {
    fn encode(&self) -> Vec<u8>;
}

/// Tier is the class of an account, which sets its limits.
pub enum Tier {
    Retail,
    Professional,
}

impl Tier {
    fn code(&self) -> u8 {
        
        match self {
            Tier::Retail => b'R',
            Tier::Professional => b'P',
        }
    }

    fn from_code(c: u8) -> Tier {
        
        match c {
            b'P' => Tier::Professional,
            _ => Tier::Retail,
        }
    }
}

/// Open asks for a trading account.
pub struct Open {
    pub account: String,
    pub owner: String,
    pub tier: Tier,
}

impl Message for Open {
    fn encode(&self) -> Vec<u8> {
        
        let mut e = Encoder::new();
        e.text(&self.account, W_ACCOUNT);
        e.text(&self.owner, W_OWNER);
        e.byte(self.tier.code());
        e.frame(T_OPEN)
    }
}

pub fn parse_open(body: &[u8]) -> Option<Open> {
    
    let mut d = Decoder::new(body);
    let m = Open {
        account: d.text(W_ACCOUNT),
        owner: d.text(W_OWNER),
        tier: Tier::from_code(d.byte()),
    };
    (!d.bad).then_some(m)
}

/// NewOrder asks to put a limit order on the book.
pub struct NewOrder {
    pub account: String,
    pub reference: String,
    pub symbol: String,
    pub side: Side,
    pub qty: i64,
    pub price: i64,
    pub note: String,
}

impl Message for NewOrder {
    fn encode(&self) -> Vec<u8> {
        
        let mut e = Encoder::new();
        e.text(&self.account, W_ACCOUNT);
        e.text(&self.reference, W_REF);
        e.text(&self.symbol, W_SYMBOL);
        e.byte(self.side.code());
        e.num(self.qty);
        e.num(self.price);
        e.text(&self.note, W_NOTE);
        e.frame(T_NEW)
    }
}

pub fn parse_new(body: &[u8]) -> Option<NewOrder> {
    
    let mut d = Decoder::new(body);
    let m = NewOrder {
        account: d.text(W_ACCOUNT),
        reference: d.text(W_REF),
        symbol: d.text(W_SYMBOL),
        side: Side::from_code(d.byte()),
        qty: d.num(),
        price: d.num(),
        note: d.text(W_NOTE),
    };
    (!d.bad).then_some(m)
}

/// Modify changes the quantity and the price of a resting order.
pub struct Modify {
    pub account: String,
    pub reference: String,
    pub qty: i64,
    pub price: i64,
}

impl Message for Modify {
    fn encode(&self) -> Vec<u8> {
        
        let mut e = Encoder::new();
        e.text(&self.account, W_ACCOUNT);
        e.text(&self.reference, W_REF);
        e.num(self.qty);
        e.num(self.price);
        e.frame(T_MODIFY)
    }
}

pub fn parse_modify(body: &[u8]) -> Option<Modify> {
    
    let mut d = Decoder::new(body);
    let m = Modify {
        account: d.text(W_ACCOUNT),
        reference: d.text(W_REF),
        qty: d.num(),
        price: d.num(),
    };
    (!d.bad).then_some(m)
}

/// Cancel takes one resting order off the book.
pub struct Cancel {
    pub account: String,
    pub reference: String,
}

impl Message for Cancel {
    fn encode(&self) -> Vec<u8> {
        
        let mut e = Encoder::new();
        e.text(&self.account, W_ACCOUNT);
        e.text(&self.reference, W_REF);
        e.frame(T_CANCEL)
    }
}

pub fn parse_cancel(body: &[u8]) -> Option<Cancel> {
    
    let mut d = Decoder::new(body);
    let m = Cancel {
        account: d.text(W_ACCOUNT),
        reference: d.text(W_REF),
    };
    (!d.bad).then_some(m)
}

/// CancelAll takes every resting order of an account off the books.
pub struct CancelAll {
    pub account: String,
}

impl Message for CancelAll {
    fn encode(&self) -> Vec<u8> {
        
        let mut e = Encoder::new();
        e.text(&self.account, W_ACCOUNT);
        e.frame(T_CANCEL_ALL)
    }
}

pub fn parse_cancel_all(body: &[u8]) -> Option<CancelAll> {
    
    let mut d = Decoder::new(body);
    let m = CancelAll { account: d.text(W_ACCOUNT) };
    (!d.bad).then_some(m)
}

/// Depth asks for the best price levels of a symbol.
pub struct Depth {
    pub symbol: String,
    pub levels: i64,
}

impl Message for Depth {
    fn encode(&self) -> Vec<u8> {
        
        let mut e = Encoder::new();
        e.text(&self.symbol, W_SYMBOL);
        e.num(self.levels);
        e.frame(T_DEPTH)
    }
}

pub fn parse_depth(body: &[u8]) -> Option<Depth> {
    
    let mut d = Decoder::new(body);
    let m = Depth { symbol: d.text(W_SYMBOL), levels: d.num() };
    (!d.bad).then_some(m)
}

/// Exposure asks for the open value of an account.
pub struct Exposure {
    pub account: String,
}

impl Message for Exposure {
    fn encode(&self) -> Vec<u8> {
        
        let mut e = Encoder::new();
        e.text(&self.account, W_ACCOUNT);
        e.frame(T_EXPOSURE)
    }
}

pub fn parse_exposure(body: &[u8]) -> Option<Exposure> {
    
    let mut d = Decoder::new(body);
    let m = Exposure { account: d.text(W_ACCOUNT) };
    (!d.bad).then_some(m)
}

/// Close asks for the settlement of the day.
pub struct Close {
    pub day: String,
}

impl Message for Close {
    fn encode(&self) -> Vec<u8> {
        
        let mut e = Encoder::new();
        e.text(&self.day, W_DAY);
        e.frame(T_CLOSE)
    }
}

pub fn parse_close(body: &[u8]) -> Option<Close> {
    
    let mut d = Decoder::new(body);
    let m = Close { day: d.text(W_DAY) };
    (!d.bad).then_some(m)
}
