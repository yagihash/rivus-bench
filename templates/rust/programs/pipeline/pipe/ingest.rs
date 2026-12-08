// ingest: the records of a batch, first the rows of the backlog, then the frames of the connection. A frame of kind 1 opens a record (its id
// and name), a frame of kind 2 gives the quantity of the record opened last, and a quantity before any record is dropped.
use crate::fakes_conn::{Conn, Frame};
use crate::fakes_db::Db;
use crate::pipe_types::Rec;

/// Wire is the frames of a connection as an iterator, until the inbox is empty.
struct Wire<'a> {
    c: &'a mut Conn,
}

impl Iterator for Wire<'_> {
    type Item = Frame;

    fn next(&mut self) -> Option<Frame> {
        {{probe}}
        self.c.read()
    }
}

pub fn ingest(c: &mut Conn, backlog: &Db) -> Vec<Rec> {
    {{probe}}
    let mut recs: Vec<Rec> = Vec::new();
    for row in backlog.scan() {
        recs.push(Rec { id: row.key, qty: row.qty, name: row.name.clone(), ..Rec::default() });
    }
    let start = recs.len();
    let wire = Wire { c };
    for f in wire {
        match f.kind {
            1 => recs.push(Rec { id: f.n, name: f.text, ..Rec::default() }),
            2 => {
                if recs.len() > start {
                    if let Some(last) = recs.last_mut() {
                        last.qty = f.n;
                    }
                }
            }
            _ => {}
        }
    }
    recs
}
