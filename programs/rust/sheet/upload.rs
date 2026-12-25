// upload: a file that the client sends with the settings it was saved with, over a fake connection. Its parts are sources.
use crate::fakes_conn::{Conn, Frame};

/// Upload is the lines of the file and the settings.
#[derive(Default)]
pub struct Upload {
    pub lines: Vec<String>,
    pub heading: String,
    pub column: String,
    pub currency: String,
    pub footer: String,
    pub alias: String,
    pub wanted: String,
    pub rate: i64,
}

/// attach sends the file and its settings as frames.
pub fn attach() -> Conn {
    
    let mut c = Conn::new();
    c.push(Frame { kind: 1, n: 0, text: source_string_at("s-line1") });
    c.push(Frame { kind: 1, n: 0, text: source_string_at("s-line2") });
    c.push(Frame { kind: 1, n: 0, text: source_string_at("s-line3") });
    c.push(Frame { kind: 2, n: 0, text: source_string_at("s-heading") });
    c.push(Frame { kind: 3, n: 0, text: source_string_at("s-column") });
    c.push(Frame { kind: 4, n: 0, text: source_string_at("s-currency") });
    c.push(Frame { kind: 5, n: 0, text: source_string_at("s-footer") });
    c.push(Frame { kind: 6, n: 0, text: source_string_at("s-alias") });
    c.push(Frame { kind: 7, n: 0, text: source_string_at("s-wanted") });
    c.push(Frame { kind: 8, n: source_at("s-rate"), text: String::new() });
    c
}

/// unpack reads the file and its settings back from the connection.
pub fn unpack(mut c: Conn) -> Upload {
    
    let mut u = Upload::default();
    while let Some(m) = c.read() {
        match m.kind {
            1 => u.lines.push(m.text),
            2 => u.heading = m.text,
            3 => u.column = m.text,
            4 => u.currency = m.text,
            5 => u.footer = m.text,
            6 => u.alias = m.text,
            7 => u.wanted = m.text,
            8 => u.rate = m.n,
            _ => {}
        }
    }
    u
}
