// The fake database (docs/G15-PLAN.md §2): the rows in insertion order, found by linear search. No map, no I/O, and no call of a source or a sink.

/// Row is a row of the fake database: an int key and fields.
#[derive(Clone)]
pub struct Row {
    pub key: i64,
    pub name: String,
    pub qty: i64,
    pub note: String,
}

/// Db is the fake database.
pub struct Db {
    rows: Vec<Row>,
}

impl Db {
    pub fn new() -> Db {
        {{probe}}
        Db { rows: Vec::new() }
    }

    /// insert adds a row at the end.
    pub fn insert(&mut self, r: Row) {
        {{probe}}
        self.rows.push(r);
    }

    /// get returns the first row with the key.
    pub fn get(&self, key: i64) -> Option<Row> {
        {{probe}}
        for r in &self.rows {
            if r.key == key {
                return Some(r.clone());
            }
        }
        None
    }

    /// update replaces the first row with the same key and says whether there was one.
    pub fn update(&mut self, r: Row) -> bool {
        {{probe}}
        for slot in self.rows.iter_mut() {
            if slot.key == r.key {
                *slot = r;
                return true;
            }
        }
        false
    }

    /// scan returns the rows in insertion order.
    pub fn scan(&self) -> &[Row] {
        {{probe}}
        &self.rows
    }
}
