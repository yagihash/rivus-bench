// A spreadsheet that recalculates: what is typed into a cell is read as a number, a text or a formula, and every cell that reads it
// is computed again.
use crate::cell::{Range, Ref};
use crate::effects::Session;
use crate::feed::{receive, submit};

fn area(from: &str, to: &str) -> Range {
    
    let from = Ref::parse(from).unwrap_or_default();
    let to = Ref::parse(to).unwrap_or_default();
    Range { from, to }
}

fn at(name: &str) -> Ref {
    
    Ref::parse(name).unwrap_or_default()
}

/// order fills an order sheet with two lines and their totals, draws it and saves the totals.
pub fn order() {
    
    let mut s = Session::new();
    let f = receive(submit());
    s.enter("A1", &f.title);
    s.enter("A2", "item");
    s.enter("B2", "qty");
    s.enter("C2", "price");
    s.enter("D2", "total");
    s.enter("A3", &f.item);
    s.enter("B3", &f.qty.to_string());
    s.enter("C3", &f.price.to_string());
    s.enter("D3", "=B3*C3");
    s.enter("A4", &f.other);
    s.enter("B4", &f.count.to_string());
    s.enter("C4", "25");
    s.enter("D4", "=B4*C4");
    s.enter("D5", "=SUM(D3:D4)");
    s.draw(area("A1", "D4"));
    s.save(area("D3", "D5"));
}

/// budget compares what was spent with a limit, then raises the spending and keeps the change log.
pub fn budget() {
    
    let mut s = Session::new();
    let f = receive(submit());
    s.enter("A1", &f.label);
    s.enter("B1", &f.limit.to_string());
    s.enter("B2", &f.spend.to_string());
    s.enter("B3", "=IF(B2>B1,\"over\",\"ok\")");
    s.enter("B4", "=B1-B2");
    s.status(at("B3"));
    s.enter("B2", &f.raise.to_string());
    s.status(at("B4"));
    s.journal();
}

/// mistakes types into a cell that the user names, asks for the sum of an area that the user writes, and tries two cells that read
/// each other.
pub fn mistakes() {
    
    let mut s = Session::new();
    let f = receive(submit());
    s.enter(&f.target, "1");
    s.enter("A1", &format!("=SUM({})", f.area));
    s.enter("B1", &f.cost.to_string());
    s.enter("C1", "=B1*2");
    s.enter("B1", "=C1+1");
    s.enter("D1", "=NOPE(B1)");
    s.draw(area("A1", "D1"));
}

/// badge joins the two parts of a name, and writes the tag it makes to a file.
pub fn badge() {
    
    let mut s = Session::new();
    let f = receive(submit());
    s.enter("A1", &f.first);
    s.enter("B1", &f.last);
    s.enter("C1", "=UPPER(B1)&\", \"&A1");
    s.enter("D1", "=LEN(C1)");
    s.enter("A2", "visitor");
    s.export("badge.csv", area("C1", "D1"));
    s.status(at("A2"));
}

/// scores sums up three scores, then withdraws the last one.
pub fn scores() {
    
    let mut s = Session::new();
    let f = receive(submit());
    s.enter("A1", &f.score_a.to_string());
    s.enter("A2", &f.score_b.to_string());
    s.enter("A3", &f.score_c.to_string());
    s.enter("B1", "=MIN(A1:A3)");
    s.enter("B2", "=MAX(A1:A2)");
    s.enter("B3", "=AVG(A1:A3)");
    s.enter("C1", "=COUNT(A1:A3)");
    s.export("scores.csv", area("B1", "C3"));
    s.clear(at("A3"));
    s.status(at("B1"));
    s.status(at("C1"));
}
