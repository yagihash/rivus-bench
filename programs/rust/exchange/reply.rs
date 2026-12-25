// reply: what the gateway sends back to a member.
use crate::book::Side;
use crate::frame::{Decoder, Encoder};
use crate::message::{Message, W_REF};

pub const T_ACK: u8 = b'a';
pub const T_REJECT: u8 = b'r';
pub const T_LEVEL: u8 = b'v';
pub const T_FILL: u8 = b'f';

const W_TEXT: usize = 64;
const W_STATE: usize = 8;

/// Ack says that an order is on the book, or has left it.
pub struct Ack {
    pub reference: String,
    pub id: i64,
    pub qty: i64,
    pub price: i64,
}

impl Message for Ack {
    fn encode(&self) -> Vec<u8> {
        
        let mut e = Encoder::new();
        e.text(&self.reference, W_REF);
        e.num(self.id);
        e.num(self.qty);
        e.num(self.price);
        e.frame(T_ACK)
    }
}

pub fn parse_ack(body: &[u8]) -> Option<Ack> {
    
    let mut d = Decoder::new(body);
    let m = Ack {
        reference: d.text(W_REF),
        id: d.num(),
        qty: d.num(),
        price: d.num(),
    };
    (!d.bad).then_some(m)
}

/// Reject says why a request was refused.
pub struct Reject {
    pub reference: String,
    pub text: String,
}

impl Message for Reject {
    fn encode(&self) -> Vec<u8> {
        
        let mut e = Encoder::new();
        e.text(&self.reference, W_REF);
        e.text(&self.text, W_TEXT);
        e.frame(T_REJECT)
    }
}

pub fn parse_reject(body: &[u8]) -> Option<Reject> {
    
    let mut d = Decoder::new(body);
    let m = Reject {
        reference: d.text(W_REF),
        text: d.text(W_TEXT),
    };
    (!d.bad).then_some(m)
}

/// Level is one price level of a depth answer.
pub struct Level {
    pub side: Side,
    pub price: i64,
    pub qty: i64,
    pub orders: i64,
}

impl Message for Level {
    fn encode(&self) -> Vec<u8> {
        
        let mut e = Encoder::new();
        e.byte(self.side.code());
        e.num(self.price);
        e.num(self.qty);
        e.num(self.orders);
        e.frame(T_LEVEL)
    }
}

pub fn parse_level(body: &[u8]) -> Option<Level> {
    
    let mut d = Decoder::new(body);
    let m = Level {
        side: Side::from_code(d.byte()),
        price: d.num(),
        qty: d.num(),
        orders: d.num(),
    };
    (!d.bad).then_some(m)
}

/// Fill tells a member that an order has traded.
pub struct Fill {
    pub reference: String,
    pub state: String,
    pub price: i64,
    pub qty: i64,
}

impl Message for Fill {
    fn encode(&self) -> Vec<u8> {
        
        let mut e = Encoder::new();
        e.text(&self.reference, W_REF);
        e.text(&self.state, W_STATE);
        e.num(self.price);
        e.num(self.qty);
        e.frame(T_FILL)
    }
}

pub fn parse_fill(body: &[u8]) -> Option<Fill> {
    
    let mut d = Decoder::new(body);
    let m = Fill {
        reference: d.text(W_REF),
        state: d.text(W_STATE),
        price: d.num(),
        qty: d.num(),
    };
    (!d.bad).then_some(m)
}
