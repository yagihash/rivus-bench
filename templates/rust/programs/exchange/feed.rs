// feed: what the members type in, whose fields are the sources, and the connection that carries their requests to the gateway.
use crate::fakes_conn::{Conn, Frame};
use crate::frame::{to_bytes, to_text};
use crate::gateway::Gateway;
use crate::message::Message;

pub struct Input {
    pub account: String,
    pub account2: String,
    pub owner: String,
    pub symbol: String,
    pub reference: String,
    pub reference2: String,
    pub note: String,
    pub note2: String,
    pub qty: i64,
    pub qty2: i64,
    pub price: i64,
    pub price2: i64,
    pub day: String,
}

pub fn typed() -> Input {
    {{probe}}
    Input {
        account: {{source "s-acct"}}source_string_at("s-acct"),
        account2: {{source "s-acct2"}}source_string_at("s-acct2"),
        owner: {{source "s-owner"}}source_string_at("s-owner"),
        symbol: {{source "s-sym"}}source_string_at("s-sym"),
        reference: {{source "s-ref"}}source_string_at("s-ref"),
        reference2: {{source "s-ref2"}}source_string_at("s-ref2"),
        note: {{source "s-note"}}source_string_at("s-note"),
        note2: {{source "s-note2"}}source_string_at("s-note2"),
        qty: {{source "s-qty"}}source_at("s-qty"),
        qty2: {{source "s-qty2"}}source_at("s-qty2"),
        price: {{source "s-px"}}source_at("s-px"),
        price2: {{source "s-px2"}}source_at("s-px2"),
        day: {{source "s-wday"}}source_string_at("s-wday"),
    }
}

fn chunk(bytes: &[u8]) -> Frame {
    {{probe}}
    Frame { kind: 0, n: 0, text: to_text(bytes) }
}

/// send writes the messages as one byte stream, cut into chunks of the given size.
pub fn send(size: usize, messages: &[&dyn Message]) -> Conn {
    {{probe}}
    let mut stream = Vec::new();
    for m in messages {
        {{layer "join"}}stream.extend(m.{{layer "enc"}}encode());
    }
    let mut c = Conn::new();
    let mut rest = &stream[..];
    while rest.len() > size {
        let part = chunk(&rest[..size]);
        c.{{layer "chunk"}}push(part);
        rest = &rest[size..];
    }
    c.push(chunk(rest));
    c
}

/// serve hands the chunks of the connection to the gateway.
pub fn serve(g: &mut Gateway<'_>, mut c: Conn) {
    {{probe}}
    while let Some(f) = c.read() {
        let bytes = to_bytes(&f.text);
        g.{{layer "recv"}}receive(&bytes);
    }
}
