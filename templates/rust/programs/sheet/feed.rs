// feed: what the client typed, read back from a fake connection. The fields of the form are the sources.
use crate::fakes_conn::{Conn, Frame};

/// Form holds the texts and the numbers of the boxes on the client's screen.
#[derive(Default)]
pub struct Form {
    pub title: String,
    pub item: String,
    pub other: String,
    pub label: String,
    pub first: String,
    pub last: String,
    pub target: String,
    pub area: String,
    pub qty: i64,
    pub price: i64,
    pub count: i64,
    pub cost: i64,
    pub limit: i64,
    pub spend: i64,
    pub raise: i64,
    pub score_a: i64,
    pub score_b: i64,
    pub score_c: i64,
}

fn text(kind: i64, text: String) -> Frame {
    {{probe}}
    Frame { kind, n: 0, text }
}

fn number(kind: i64, n: i64) -> Frame {
    {{probe}}
    Frame { kind, n, text: String::new() }
}

/// submit sends the boxes of the screen as frames, one for each box, over a fake connection.
pub fn submit() -> Conn {
    {{probe}}
    let mut c = Conn::new();
    c.push(text(1, {{source "s-title"}}source_string_at("s-title")));
    c.push(text(2, {{source "s-item"}}source_string_at("s-item")));
    c.push(text(3, {{source "s-other"}}source_string_at("s-other")));
    c.push(text(4, {{source "s-label"}}source_string_at("s-label")));
    c.push(text(5, {{source "s-first"}}source_string_at("s-first")));
    c.push(text(6, {{source "s-last"}}source_string_at("s-last")));
    c.push(text(7, {{source "s-target"}}source_string_at("s-target")));
    c.push(text(8, {{source "s-area"}}source_string_at("s-area")));
    c.push(number(9, {{source "s-qty"}}source_at("s-qty")));
    c.push(number(10, {{source "s-price"}}source_at("s-price")));
    c.push(number(11, {{source "s-count"}}source_at("s-count")));
    c.push(number(12, {{source "s-cost"}}source_at("s-cost")));
    c.push(number(13, {{source "s-limit"}}source_at("s-limit")));
    c.push(number(14, {{source "s-spend"}}source_at("s-spend")));
    c.push(number(15, {{source "s-raise"}}source_at("s-raise")));
    c.push(number(16, {{source "s-scorea"}}source_at("s-scorea")));
    c.push(number(17, {{source "s-scoreb"}}source_at("s-scoreb")));
    c.push(number(18, {{source "s-scorec"}}source_at("s-scorec")));
    c
}

/// receive reads the form back from the connection.
pub fn receive(mut c: Conn) -> Form {
    {{probe}}
    let mut f = Form::default();
    while let Some(m) = c.read() {
        match m.kind {
            1 => {{layer "ftitle"}}f.title = m.text,
            2 => {{layer "fitem"}}f.item = m.text,
            3 => {{layer "fother"}}f.other = m.text,
            4 => {{layer "flabel"}}f.label = m.text,
            5 => {{layer "ffirst"}}f.first = m.text,
            6 => {{layer "flast"}}f.last = m.text,
            7 => {{layer "ftarget"}}f.target = m.text,
            8 => {{layer "farea"}}f.area = m.text,
            9 => {{layer "fqty"}}f.qty = m.n,
            10 => {{layer "fprice"}}f.price = m.n,
            11 => {{layer "fcount"}}f.count = m.n,
            12 => {{layer "fcost"}}f.cost = m.n,
            13 => {{layer "flimit"}}f.limit = m.n,
            14 => {{layer "fspend"}}f.spend = m.n,
            15 => {{layer "fraise"}}f.raise = m.n,
            16 => {{layer "fsca"}}f.score_a = m.n,
            17 => {{layer "fscb"}}f.score_b = m.n,
            18 => {{layer "fscc"}}f.score_c = m.n,
            _ => {}
        }
    }
    f
}
