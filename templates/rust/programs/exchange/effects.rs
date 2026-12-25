// effects: the fake writes of the gateway and the member's end of the connection. Replies go over the network, the blotter into the
// database, and the audit trail and the exposure report into files.
use crate::book::Order;
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_db::{Db, Row};
use crate::fakes_fs::Fs;
use crate::frame::{self, to_bytes, to_text, Reframer};
use crate::gateway::Out;
use crate::reply::{parse_ack, parse_level, parse_reject, T_ACK, T_LEVEL, T_REJECT};

pub struct Effects {
    conn: Conn,
    fs: Fs,
    db: Db,
}

impl Effects {
    pub fn new() -> Effects {
        {{probe}}
        Effects { conn: Conn::new(), fs: Fs::new(), db: Db::new() }
    }
}

impl Out for Effects {
    fn send(&mut self, frame: &[u8]) {
        {{probe}}
        let text = to_text(frame);
        self.conn.{{layer "wro"}}write(Frame { kind: 0, n: 0, text });
    }

    fn blot(&mut self, o: &Order) {
        {{probe}}
        self.db.insert(Row { key: o.id, name: o.account.clone(), qty: o.qty, note: o.note.clone() });
        {{sink "k-blot"}}sink_string_at("k-blot", &o.note);
    }

    fn audit(&mut self, line: &str) {
        {{probe}}
        self.fs.append("audit.log", line);
        {{sink "k-audit"}}sink_string_at("k-audit", line);
    }

    fn exposure(&mut self, line: &str) {
        {{probe}}
        self.fs.append("exposure.txt", line);
        {{sink "k-expo"}}sink_string_at("k-expo", line);
    }
}

/// receive is the member's end of the connection: it reads the replies and shows each on the screen.
pub fn receive(e: &Effects) {
    {{probe}}
    let mut stream = Reframer::new();
    for sent in e.conn.sent() {
        let bytes = to_bytes(&sent.text);
        for f in stream.{{layer "rfd"}}feed(&bytes) {
            {{layer "shw"}}show(&f);
        }
    }
}

fn show(f: &frame::Frame) {
    {{probe}}
    match f.kind {
        T_ACK => {
            if let Some(m) = {{layer "gak"}}parse_ack(&f.body) {
                {{sink "k-ack-ref"}}sink_string_at("k-ack-ref", &m.reference);
                {{sink "k-ack-qty"}}sink_at("k-ack-qty", m.qty);
                {{sink "k-ack-px"}}sink_at("k-ack-px", m.price);
            }
        }
        T_REJECT => {
            if let Some(m) = {{layer "grj"}}parse_reject(&f.body) {
                let line = format!("{} {}", m.reference, m.text);
                {{sink "k-rej"}}sink_string_at("k-rej", &line);
            }
        }
        T_LEVEL => {
            if let Some(m) = {{layer "glv"}}parse_level(&f.body) {
                {{sink "k-lvl-px"}}sink_at("k-lvl-px", m.price);
                {{sink "k-lvl-qty"}}sink_at("k-lvl-qty", m.qty);
            }
        }
        _ => {}
    }
}
