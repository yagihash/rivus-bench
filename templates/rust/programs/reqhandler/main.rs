// The entry of the request handler (docs/G15-PLAN.md §1): world and request make the input, serve runs the layers
// decode -> validate -> service (a trait object) -> repo, and then respond and audit.
use crate::audit::audit;
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_db::{Db, Row};
use crate::fakes_fs::Fs;
use crate::req_decode::decode;
use crate::req_types::Request;
use crate::req_validate::validate;
use crate::respond::respond;
use crate::svc_repo::Repo;
use crate::svc_service::{new_service, Reply};

/// world is what every request finds: a database with one row and a file with one line of notes.
fn world() -> (Db, Fs) {
    {{probe}}
    let mut db = Db::new();
    db.insert(Row { key: {{source "r-key"}}source_at("r-key"), name: String::from("seed"), qty: 1, note: String::new() });
    let mut fs = Fs::new();
    fs.write_file("notes", &{{source "r-line"}}source_string_at("r-line"));
    (db, fs)
}

/// request puts a request on a connection: a header frame and a body frame, in the wrong order when swap is set.
fn request(id: i64, swap: bool) -> Conn {
    {{probe}}
    let mut c = Conn::new();
    let h = Frame { kind: 1, n: id, text: format!(" {}", {{source "r-hdr"}}source_string_at("r-hdr")) };
    let b = Frame { kind: 2, n: {{source "r-qty"}}source_at("r-qty"), text: {{source "r-name"}}source_string_at("r-name") };
    if swap {
        c.push(b);
        c.push(h);
    } else {
        c.push(h);
        c.push(b);
    }
    c
}

/// serve is the entry of a request: decode, validate, run the service, answer, audit.
fn serve(c: &mut Conn, db: &mut Db, fs: &mut Fs) {
    {{probe}}
    let mut out = Conn::new();
    let mut r = Request::default();
    let hook = |row: &Row| {
        {{probe}}
        {{sink "k-qty"}}sink_at("k-qty", row.qty);
        {{sink "k-name"}}sink_string_at("k-name", &row.name);
    };
    let res = match {{layer "dec"}}decode(c, &mut r) {
        Err(e) => Reply { status: 400, body: format!("{}", e), push: String::new() },
        Ok(()) => match validate(&r) {
            Some(e) => Reply { status: e.status(), body: format!("{}", e), push: String::new() },
            None => {
                let mut s = new_service(Repo::new(db), fs, &hook, d());
                s.{{layer "svc"}}handle(&r)
            }
        },
    };
    respond(&mut out, &res);
    audit(fs, &r, &res);
}

// req_ok is a request with a new id; req_upd names the key of the seed row, read back from the database; req_bad sends the frames in the
// wrong order.
pub fn req_ok() {
    {{probe}}
    let (mut db, mut fs) = world();
    let mut c = request({{source "r-id"}}source_at("r-id"), false);
    serve(&mut c, &mut db, &mut fs);
}

pub fn req_upd() {
    {{probe}}
    let (mut db, mut fs) = world();
    let seed = db.scan()[0].key;
    let mut c = Conn::new();
    c.push(Frame { kind: 1, n: seed, text: String::from("t1") });
    c.push(Frame { kind: 2, n: 3, text: String::from("bolt") });
    serve(&mut c, &mut db, &mut fs);
}

pub fn req_bad() {
    {{probe}}
    let (mut db, mut fs) = world();
    let mut c = request(7, true);
    serve(&mut c, &mut db, &mut fs);
}
