// effects: the fake writes of the gateway and the member's end of the connection. Replies go over the network, the blotter and the
// journal into the database, and the audit trail, the exposure report, the tape and the settlement into files.
use crate::book::Order;
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_db::{Db, Row};
use crate::fakes_fs::Fs;
use crate::frame::{self, to_bytes, to_text, Reframer};
use crate::gateway::Out;
use crate::ledger::Entry;
use crate::reply::{parse_ack, parse_fill, parse_level, parse_reject, T_ACK, T_FILL, T_LEVEL, T_REJECT};

pub struct Effects {
    conn: Conn,
    fs: Fs,
    db: Db,
}

impl Effects {
    pub fn new() -> Effects {
        
        Effects { conn: Conn::new(), fs: Fs::new(), db: Db::new() }
    }
}

impl Out for Effects {
    fn send(&mut self, frame: &[u8]) {
        
        let text = to_text(frame);
        self.conn.write(Frame { kind: 0, n: 0, text });
    }

    fn blot(&mut self, o: &Order) {
        
        self.db.insert(Row { key: o.id, name: o.account.clone(), qty: o.qty, note: o.note.clone() });
        sink_string_at("k-blot", &o.note);
    }

    fn audit(&mut self, line: &str) {
        
        self.fs.append("audit.log", line);
        sink_string_at("k-audit", line);
    }

    fn exposure(&mut self, line: &str) {
        
        self.fs.append("exposure.txt", line);
        sink_string_at("k-expo", line);
    }

    fn post(&mut self, e: &Entry) {
        
        self.db.insert(Row { key: e.seq, name: e.account.clone(), qty: e.amount, note: e.memo.clone() });
        sink_string_at("k-led-acct", &format!("{} {}", e.account, e.asset));
        sink_at("k-led-amt", e.amount);
        sink_string_at("k-led-memo", &e.memo);
    }

    fn print(&mut self, line: &str) {
        
        self.fs.append("tape.csv", line);
        sink_string_at("k-tape", line);
    }

    fn settle(&mut self, line: &str) {
        
        self.fs.append("settlement.txt", line);
        sink_string_at("k-net", line);
    }
}

/// receive is the member's end of the connection: it reads the replies and shows each on the screen.
pub fn receive(e: &Effects) {
    
    let mut stream = Reframer::new();
    for sent in e.conn.sent() {
        let bytes = to_bytes(&sent.text);
        for f in stream.feed(&bytes) {
            show(&f);
        }
    }
}

fn show(f: &frame::Frame) {
    
    match f.kind {
        T_ACK => {
            if let Some(m) = parse_ack(&f.body) {
                sink_string_at("k-ack-ref", &m.reference);
                sink_at("k-ack-qty", m.qty);
                sink_at("k-ack-px", m.price);
            }
        }
        T_REJECT => {
            if let Some(m) = parse_reject(&f.body) {
                let line = format!("{} {}", m.reference, m.text);
                sink_string_at("k-rej", &line);
            }
        }
        T_LEVEL => {
            if let Some(m) = parse_level(&f.body) {
                sink_at("k-lvl-px", m.price);
                sink_at("k-lvl-qty", m.qty);
            }
        }
        T_FILL => {
            if let Some(m) = parse_fill(&f.body) {
                sink_string_at("k-fill-ref", &m.reference);
                sink_string_at("k-fill-st", &m.state);
                sink_at("k-fill-px", m.price);
                sink_at("k-fill-qty", m.qty);
            }
        }
        _ => {}
    }
}
