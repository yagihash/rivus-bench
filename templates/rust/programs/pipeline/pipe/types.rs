// The record of a batch, the receivers of the fan-out and the aggregate. The aggregate is written to the log by its Display.
use std::fmt;

/// Rec is one record of a batch.
#[derive(Clone, Default)]
pub struct Rec {
    pub id: i64,
    pub qty: i64,
    pub name: String,
    pub over: bool,
}

/// Receiver is a consumer of the fan-out.
pub trait Receiver {
    fn take(&mut self, r: &Rec);
}

/// fanout hands the record to every receiver, in the order of the Vec.
pub fn fanout(r: &Rec, rs: &mut Vec<Box<dyn Receiver + '_>>) {
    {{probe}}
    for x in rs.iter_mut() {
        x.{{layer "take"}}take(r);
    }
}

/// Agg is the aggregate of a batch: the sum of the quantities and the number of records.
pub struct Agg {
    pub sum: i64,
    pub n: i64,
}

impl Agg {
    /// report returns the sum and the count.
    pub fn report(&self) -> (i64, i64) {
        {{probe}}
        (self.sum, self.n)
    }
}

/// Tally is the receiver that adds the record to the aggregate.
pub struct Tally<'a> {
    pub agg: &'a mut Agg,
}

impl Receiver for Tally<'_> {
    fn take(&mut self, r: &Rec) {
        {{probe}}
        self.agg.sum += r.qty;
        self.agg.n += 1;
    }
}

/// The text of an aggregate in the log: format! calls it.
impl fmt::Display for Agg {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        {{probe}}
        write!(f, "agg {}", self.sum)
    }
}

/// Cell is an element of the list that a marking stage works on.
#[derive(Clone, Default)]
pub struct Cell {
    pub mark: String,
    pub rest: String,
}

/// mark_stage is a stage function: it takes the cell i out of the list and writes its mark.
pub fn mark_stage(cells: &mut Vec<Cell>, i: usize, v: String) {
    {{probe}}
    let c = {{layer "ctake"}}&mut cells[i];
    {{layer "cwrite"}}c.mark = v;
}
