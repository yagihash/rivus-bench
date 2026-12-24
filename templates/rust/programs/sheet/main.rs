// A spreadsheet that recalculates: what is typed into a cell is read as a number, a text or a formula, and every cell that reads it
// is computed again.
use crate::{cell::{Range, Ref}, format::Money, report::Layout};
use crate::effects::{Desk, Session};
use crate::{feed::{receive, submit}, upload::{attach, unpack}};

fn area(from: &str, to: &str) -> Range {
    {{probe}}
    let from = Ref::parse(from).unwrap_or_default();
    let to = Ref::parse(to).unwrap_or_default();
    Range { from, to }
}

fn at(name: &str) -> Ref {
    {{probe}}
    Ref::parse(name).unwrap_or_default()
}

/// order fills an order sheet with two lines and their totals, draws it and saves the totals.
pub fn order() {
    {{probe}}
    let mut s = Session::new();
    let f = receive(submit());
    s.{{layer "otitle"}}enter("A1", &f.title);
    s.enter("A2", "item");
    s.enter("B2", "qty");
    s.enter("C2", "price");
    s.enter("D2", "total");
    s.{{layer "oitem"}}enter("A3", &f.item);
    s.{{layer "oqty"}}enter("B3", &f.qty.to_string());
    s.{{layer "oprice"}}enter("C3", &f.price.to_string());
    s.enter("D3", "=B3*C3");
    s.{{layer "oother"}}enter("A4", &f.other);
    s.{{layer "ocount"}}enter("B4", &f.count.to_string());
    s.enter("C4", "25");
    s.enter("D4", "=B4*C4");
    s.enter("D5", "=SUM(D3:D4)");
    s.draw(area("A1", "D4"));
    s.save(area("D3", "D5"));
}

/// budget compares what was spent with a limit, then raises the spending and keeps the change log.
pub fn budget() {
    {{probe}}
    let mut s = Session::new();
    let f = receive(submit());
    s.{{layer "blabel"}}enter("A1", &f.label);
    s.{{layer "blimit"}}enter("B1", &f.limit.to_string());
    s.{{layer "bspend"}}enter("B2", &f.spend.to_string());
    s.enter("B3", "=IF(B2>B1,\"over\",\"ok\")");
    s.enter("B4", "=B1-B2");
    s.status(at("B3"));
    s.{{layer "braise"}}enter("B2", &f.raise.to_string());
    s.status(at("B4"));
    s.journal();
}

/// mistakes types into a cell that the user names, asks for the sum of an area that the user writes, and tries two cells that read
/// each other.
pub fn mistakes() {
    {{probe}}
    let mut s = Session::new();
    let f = receive(submit());
    s.{{layer "mtarget"}}enter(&f.target, "1");
    s.{{layer "marea"}}enter("A1", &format!("=SUM({})", f.area));
    s.{{layer "mcost"}}enter("B1", &f.cost.to_string());
    s.enter("C1", "=B1*2");
    s.enter("B1", "=C1+1");
    s.enter("D1", "=NOPE(B1)");
    s.draw(area("A1", "D1"));
}

/// badge joins the two parts of a name, and writes the tag it makes to a file.
pub fn badge() {
    {{probe}}
    let mut s = Session::new();
    let f = receive(submit());
    s.{{layer "gfirst"}}enter("A1", &f.first);
    s.{{layer "glast"}}enter("B1", &f.last);
    s.enter("C1", "=UPPER(B1)&\", \"&A1");
    s.enter("D1", "=LEN(C1)");
    s.enter("A2", "visitor");
    s.export("badge.csv", area("C1", "D1"));
    s.status(at("A2"));
}

/// scores sums up three scores, then withdraws the last one.
pub fn scores() {
    {{probe}}
    let mut s = Session::new();
    let f = receive(submit());
    s.{{layer "ha"}}enter("A1", &f.score_a.to_string());
    s.{{layer "hb"}}enter("A2", &f.score_b.to_string());
    s.{{layer "hc"}}enter("A3", &f.score_c.to_string());
    s.enter("B1", "=MIN(A1:A3)");
    s.enter("B2", "=MAX(A1:A2)");
    s.enter("B3", "=AVG(A1:A3)");
    s.enter("C1", "=COUNT(A1:A3)");
    s.export("scores.csv", area("B1", "C3"));
    s.clear(at("A3"));
    s.status(at("B1"));
    s.status(at("C1"));
}

/// revise changes a plan, takes some of the changes back and keeps the list of those that are left.
pub fn revise() {
    {{probe}}
    let mut d = Desk::new();
    let f = receive(submit());
    d.{{layer "rtitle"}}write("A1", &f.title);
    d.{{layer "rlimit"}}write("B1", &f.limit.to_string());
    d.{{layer "rspend"}}write("B2", &f.spend.to_string());
    d.{{layer "rraise"}}write("B2", &f.raise.to_string());
    d.write("B3", "=B1-B2");
    d.write("A1", &f.label);
    d.undo();
    d.session.draw(area("A1", "B3"));
    d.undo();
    d.undo();
    d.session.status(at("B2"));
    d.redo();
    d.pending();
}

/// intake reads the lines of an uploaded file into the sheet and passes parts of it on.
pub fn intake() {
    {{probe}}
    let mut d = Desk::new();
    let u = unpack(attach());
    d.{{layer "iload"}}load(&u.lines, at("A1"));
    d.session.draw(area("A1", "C1"));
    d.session.status(at("A2"));
    d.session.export("intake.csv", area("A1", "C3"));
    d.session.save(area("A3", "C3"));
}

/// statement prices two lines, shows each with its amount as money and saves the sum of the tax on them.
pub fn statement() {
    {{probe}}
    let mut d = Desk::new();
    let f = receive(submit());
    let u = unpack(attach());
    d.{{layer "sitem"}}write("A1", &f.item);
    d.{{layer "sprice"}}write("B1", &f.price.to_string());
    d.{{layer "sother"}}write("A2", &f.other);
    d.{{layer "scost"}}write("B2", &f.cost.to_string());
    d.{{layer "srate"}}write("D1", &u.rate.to_string());
    if u.rate < 0 || u.rate > 500 {
        d.reject(&format!("rate out of range: {}", u.rate));
    }
    d.write("C1", "=B1*D1/100");
    d.write("C2", "=B2*D1/100");
    d.styles.{{layer "smoney"}}set(2, Box::new(Money { symbol: u.currency }));
    let layout = Layout { heading: u.heading, columns: vec!["item".to_string(), u.column], footer: u.footer };
    d.{{layer "spage"}}page(area("A1", "B2"), &layout);
    d.total(area("C1", "C2"));
}

/// catalog names two ranges, adds up a range by its name and lists the names.
pub fn catalog() {
    {{probe}}
    let mut d = Desk::new();
    let f = receive(submit());
    let u = unpack(attach());
    d.{{layer "ca"}}write("A1", &f.score_a.to_string());
    d.{{layer "cb"}}write("A2", &f.score_b.to_string());
    d.{{layer "cc"}}write("B1", &f.count.to_string());
    d.names.{{layer "cdef"}}define(&u.alias, area("A1", "A2"));
    d.names.define("visits", area("B1", "B1"));
    d.sum("C1", &u.alias);
    d.{{layer "cwanted"}}sum("C2", &u.wanted);
    d.session.status(at("C1"));
    d.list_names();
}
