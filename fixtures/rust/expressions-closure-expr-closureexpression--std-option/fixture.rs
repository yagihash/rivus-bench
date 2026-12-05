use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // Option::map runs the closure for Some, unwrap_or_else for None; d() chooses which one the Option is.
    let o = if d() { Some(2) } else { None };
    let m = o.map(|x| {
        let _a = p("fixture.rs:8:19 closure");
        t(2);
        x + 1
    });
    let u = o.unwrap_or_else(|| {
        let _a = p("fixture.rs:13:30 closure");
        t(3);
        7
    });
    t(100 + u);
    t(200 + m.unwrap_or(0));
    t(9);
}
