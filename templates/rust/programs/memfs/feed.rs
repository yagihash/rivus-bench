// feed: the requests of the scenarios and the feed that reads them back from a fake connection. The fields of a request are the sources.
use crate::fakes_conn::{Conn, Frame};
use crate::model::Req;

/// request is what a client sends: its fields are the sources.
pub fn request() -> Req {
    {{probe}}
    Req {
        name: {{source "s-name"}}source_string_at("s-name"),
        other: {{source "s-fname2"}}source_string_at("s-fname2"),
        body: {{source "s-body"}}source_string_at("s-body"),
        owner: {{source "s-owner"}}source_string_at("s-owner"),
        group: {{source "s-group"}}source_string_at("s-group"),
        mode: {{source "s-mode"}}source_string_at("s-mode"),
        target: {{source "s-target"}}source_string_at("s-target"),
        hint: {{source "s-hint"}}source_string_at("s-hint"),
    }
}

fn frame(kind: i64, text: &str) -> Frame {
    {{probe}}
    Frame { kind, n: 0, text: text.to_string() }
}

/// wire sends requests over a fake connection as frames: 1 name, 2 second name, 3 body, 4 owner, 5 group, 6 mode, 7 target, 8 hint, and 0 to
/// end a request.
pub fn wire(rs: &[Req]) -> Conn {
    {{probe}}
    let mut c = Conn::new();
    for r in rs {
        c.push(frame(1, &r.name));
        c.push(frame(2, &r.other));
        c.push(frame(3, &r.body));
        c.push(frame(4, &r.owner));
        c.push(frame(5, &r.group));
        c.push(frame(6, &r.mode));
        c.push(frame(7, &r.target));
        c.push(frame(8, &r.hint));
        c.push(frame(0, ""));
    }
    c
}

/// feed reads the requests back from the connection, in the order they were sent.
pub fn feed(mut c: Conn) -> Vec<Req> {
    {{probe}}
    let mut rs = Vec::new();
    let mut r = Req::default();
    while let Some(f) = c.read() {
        match f.kind {
            1 => {{layer "fnm"}}r.name = f.text,
            2 => {{layer "fot"}}r.other = f.text,
            3 => {{layer "fbd"}}r.body = f.text,
            4 => {{layer "fow"}}r.owner = f.text,
            5 => {{layer "fgr"}}r.group = f.text,
            6 => {{layer "fmo"}}r.mode = f.text,
            7 => {{layer "ftg"}}r.target = f.text,
            8 => {{layer "fhi"}}r.hint = f.text,
            _ => {
                rs.push(r);
                r = Req::default();
            }
        }
    }
    rs
}
