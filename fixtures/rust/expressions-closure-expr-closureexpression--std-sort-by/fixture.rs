use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // sort_by calls the comparator; how many times and with which pairs is std's choice (insertion sort on three elements), so a
    // toolchain bump may change this truth.
    let mut v = vec![3, 1, 2];
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:9:15 closure");
        t(2);
        a.cmp(b)
    });
    t(100 + v[0]);
    t(9);
}
