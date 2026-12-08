// decode: the frames of a connection become a Request. `?` turns a bad frame into a DecodeError through From.
use crate::fakes_conn::{Conn, Frame};
use crate::req_types::{Item, Request};
use std::fmt;

/// BadFrame is a frame of the wrong kind, or no frame.
pub struct BadFrame {
    pub kind: i64,
}

/// DecodeError is what decode answers with.
pub struct DecodeError {
    pub kind: i64,
}

impl From<BadFrame> for DecodeError {
    fn from(e: BadFrame) -> DecodeError {
        {{probe}}
        DecodeError { kind: e.kind }
    }
}

impl fmt::Display for DecodeError {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        {{probe}}
        write!(f, "bad frame {}", self.kind)
    }
}

fn expect(c: &mut Conn, kind: i64) -> Result<Frame, BadFrame> {
    {{probe}}
    match c.read() {
        Some(f) if f.kind == kind => Ok(f),
        Some(f) => Err(BadFrame { kind: f.kind }),
        None => Err(BadFrame { kind: -1 }),
    }
}

/// decode reads a header frame and a body frame from c into r; they have to come in that order.
pub fn decode(c: &mut Conn, r: &mut Request) -> Result<(), DecodeError> {
    {{probe}}
    let h = expect(c, 1)?;
    let b = expect(c, 2)?;
    r.id = h.n;
    r.tag = h.text.trim().to_string();
    r.item = Item { name: b.text, qty: b.n, ..Item::default() };
    Ok(())
}
