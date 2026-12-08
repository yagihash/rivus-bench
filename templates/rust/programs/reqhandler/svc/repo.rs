// repo: the repository over the fake database. `saved` is called with every row that was written.
use crate::fakes_db::{Db, Row};
use crate::req_types::Item;

/// Repo is the repository.
pub struct Repo<'a> {
    db: &'a mut Db,
}

impl<'a> Repo<'a> {
    pub fn new(db: &'a mut Db) -> Repo<'a> {
        {{probe}}
        Repo { db }
    }

    /// find returns the row with the id as its key.
    pub fn find(&self, id: i64) -> Option<Row> {
        {{probe}}
        for row in self.db.scan() {
            if row.key == id {
                return Some(row.clone());
            }
        }
        None
    }

    /// add inserts a new row for the item.
    pub fn add(&mut self, id: i64, it: &Item, saved: &dyn Fn(&Row)) {
        {{probe}}
        let row = Row { key: id, name: it.name.clone(), qty: it.qty, note: it.note.clone() };
        self.db.insert(row.clone());
        {{layer "hook-add"}}saved(&row);
    }

    /// update adds the quantity of the item to the row and returns the new total.
    pub fn update(&mut self, old: Row, it: &Item, saved: &dyn Fn(&Row)) -> i64 {
        {{probe}}
        let row = Row { qty: old.qty + it.qty, ..old };
        self.db.update(row.clone());
        {{layer "hook-upd"}}saved(&row);
        row.qty
    }
}
