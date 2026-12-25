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
    {{probe}}
    let mut c = Conn::new();
    c.push(Frame { kind: 1, n: 0, text: {{source "s-line1"}}source_string_at("s-line1") });
    c.push(Frame { kind: 1, n: 0, text: {{source "s-line2"}}source_string_at("s-line2") });
    c.push(Frame { kind: 1, n: 0, text: {{source "s-line3"}}source_string_at("s-line3") });
    c.push(Frame { kind: 2, n: 0, text: {{source "s-heading"}}source_string_at("s-heading") });
    c.push(Frame { kind: 3, n: 0, text: {{source "s-column"}}source_string_at("s-column") });
    c.push(Frame { kind: 4, n: 0, text: {{source "s-currency"}}source_string_at("s-currency") });
    c.push(Frame { kind: 5, n: 0, text: {{source "s-footer"}}source_string_at("s-footer") });
    c.push(Frame { kind: 6, n: 0, text: {{source "s-alias"}}source_string_at("s-alias") });
    c.push(Frame { kind: 7, n: 0, text: {{source "s-wanted"}}source_string_at("s-wanted") });
    c.push(Frame { kind: 8, n: {{source "s-rate"}}source_at("s-rate"), text: String::new() });
    c
}

/// unpack reads the file and its settings back from the connection.
pub fn unpack(mut c: Conn) -> Upload {
    {{probe}}
    let mut u = Upload::default();
    while let Some(m) = c.read() {
        match m.kind {
            1 => {{layer "ulines"}}u.lines.push(m.text),
            2 => {{layer "uheading"}}u.heading = m.text,
            3 => {{layer "ucolumn"}}u.column = m.text,
            4 => {{layer "ucurrency"}}u.currency = m.text,
            5 => {{layer "ufooter"}}u.footer = m.text,
            6 => {{layer "ualias"}}u.alias = m.text,
            7 => {{layer "uwanted"}}u.wanted = m.text,
            8 => {{layer "urate"}}u.rate = m.n,
            _ => {}
        }
    }
    u
}
