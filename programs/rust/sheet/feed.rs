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
    
    Frame { kind, n: 0, text }
}

fn number(kind: i64, n: i64) -> Frame {
    
    Frame { kind, n, text: String::new() }
}

/// submit sends the boxes of the screen as frames, one for each box, over a fake connection.
pub fn submit() -> Conn {
    
    let mut c = Conn::new();
    c.push(text(1, source_string_at("s-title")));
    c.push(text(2, source_string_at("s-item")));
    c.push(text(3, source_string_at("s-other")));
    c.push(text(4, source_string_at("s-label")));
    c.push(text(5, source_string_at("s-first")));
    c.push(text(6, source_string_at("s-last")));
    c.push(text(7, source_string_at("s-target")));
    c.push(text(8, source_string_at("s-area")));
    c.push(number(9, source_at("s-qty")));
    c.push(number(10, source_at("s-price")));
    c.push(number(11, source_at("s-count")));
    c.push(number(12, source_at("s-cost")));
    c.push(number(13, source_at("s-limit")));
    c.push(number(14, source_at("s-spend")));
    c.push(number(15, source_at("s-raise")));
    c.push(number(16, source_at("s-scorea")));
    c.push(number(17, source_at("s-scoreb")));
    c.push(number(18, source_at("s-scorec")));
    c
}

/// receive reads the form back from the connection.
pub fn receive(mut c: Conn) -> Form {
    
    let mut f = Form::default();
    while let Some(m) = c.read() {
        match m.kind {
            1 => f.title = m.text,
            2 => f.item = m.text,
            3 => f.other = m.text,
            4 => f.label = m.text,
            5 => f.first = m.text,
            6 => f.last = m.text,
            7 => f.target = m.text,
            8 => f.area = m.text,
            9 => f.qty = m.n,
            10 => f.price = m.n,
            11 => f.count = m.n,
            12 => f.cost = m.n,
            13 => f.limit = m.n,
            14 => f.spend = m.n,
            15 => f.raise = m.n,
            16 => f.score_a = m.n,
            17 => f.score_b = m.n,
            18 => f.score_c = m.n,
            _ => {}
        }
    }
    f
}
