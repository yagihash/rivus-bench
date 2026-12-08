// store: the receiver that writes a row to the fake database. `label` is the stage that makes the note of the row.
use crate::fakes_db::{Db, Row};
use crate::pipe_stage::Stage;
use crate::pipe_types::{Rec, Receiver};

pub struct Store<'a> {
    pub db: &'a mut Db,
    pub label: &'a mut Stage<String>,
}

impl Receiver for Store<'_> {
    /// take inserts the row of the record.
    fn take(&mut self, r: &Rec) {
        {{probe}}
        let note = self.label.{{layer "lbl"}}run(kind(r).to_string());
        self.db.insert(Row { key: r.id, name: r.name.clone(), qty: r.qty, note });
    }
}

/// kind is the kind of a record: the names that the store knows get the same kind as the others.
fn kind(r: &Rec) -> &'static str {
    {{probe}}
    if r.over {
        return "big";
    }
    match r.name.as_str() {
        "bolt" | "seed" => "ok",
        _ => "ok",
    }
}
