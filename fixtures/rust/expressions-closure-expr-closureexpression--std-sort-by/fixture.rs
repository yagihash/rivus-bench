use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // sort_by calls the comparator. Two elements need exactly one comparison in every sort algorithm, so the truth does not depend on
    // the sort that std uses.
    let mut v = vec![2, 1];
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:9:15 closure");
        t(2);
        a.cmp(b)
    });
    t(100 + v[0]);
    t(9);
}
