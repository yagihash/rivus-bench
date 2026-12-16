// journal: the log of what was done to the file system: a first-in first-out list of records and a cursor that reads them back. A journal is
// a trait with two implementations: the one in a database, which replays to the journal sink, and the one in memory, which replays to the
// export.
use crate::model::Out;

/// Record is one thing that was done: an operation and the name it was done to.
#[derive(Clone)]
pub struct Record {
    pub op: String,
    pub name: String,
}

/// Journal keeps records in the order they were appended.
pub trait Journal {
    fn append(&mut self, r: Record);
    fn next(&mut self) -> Record;
    fn replay(&mut self, out: &mut dyn Out);
}

/// DbJournal is the journal that lives in a database.
pub struct DbJournal {
    recs: Vec<Record>,
    pos: usize,
}

impl Journal for DbJournal {
    fn append(&mut self, r: Record) {
        {{probe}}
        self.recs.push(r);
    }

    /// next is the record at the cursor; the cursor moves on.
    fn next(&mut self) -> Record {
        {{probe}}
        let r = self.recs[self.pos].clone();
        self.pos += 1;
        r
    }

    fn replay(&mut self, out: &mut dyn Out) {
        {{probe}}
        while self.pos < self.recs.len() {
            let r = self.{{layer "jrn"}}next();
            out.{{layer "jrj"}}journal(&(r.op + " " + &r.name));
        }
    }
}

/// new_db makes a journal that lives in a database.
pub fn new_db() -> Box<dyn Journal> {
    {{probe}}
    Box::new(DbJournal { recs: Vec::new(), pos: 0 })
}

/// MemJournal is the journal that lives in memory.
pub struct MemJournal {
    recs: Vec<Record>,
}

impl Journal for MemJournal {
    fn append(&mut self, r: Record) {
        {{probe}}
        self.recs.push(r);
    }

    fn next(&mut self) -> Record {
        {{probe}}
        self.recs.remove(0)
    }

    fn replay(&mut self, out: &mut dyn Out) {
        {{probe}}
        while !self.recs.is_empty() {
            let r = self.next();
            out.export(&(r.op + " " + &r.name));
        }
    }
}

/// new_mem makes a journal that lives in memory.
pub fn new_mem() -> Box<dyn Journal> {
    {{probe}}
    Box::new(MemJournal { recs: Vec::new() })
}
