// The skeleton of the request handler (G15-RUST-1, 1/2): the fakes, one request through the network, a row in the database and a line in the audit file.
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_db::{Db, Row};
use crate::fakes_fs::Fs;

pub fn req_ok() {
    {{probe}}
    let mut db = Db::new();
    db.insert(Row { key: {{source "r-key"}}source_at("r-key"), name: String::from("seed"), qty: 1, note: String::new() });
    let mut c = Conn::new();
    c.push(Frame { kind: 2, n: {{source "r-qty"}}source_at("r-qty"), text: String::new() });
    let mut fs = Fs::new();
    if let Some(f) = c.read() {
        db.insert(Row { key: 5, name: String::from("new"), qty: f.n, note: String::new() });
    }
    let qty = db.scan()[1].qty;
    fs.append("audit", "done");
    {{sink "k-qty"}}sink_at("k-qty", qty);
    let seed = db.scan()[0].key;
    {{sink "k-key"}}sink_at("k-key", seed);
}
