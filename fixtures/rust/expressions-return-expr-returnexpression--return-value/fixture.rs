use crate::rt::{d, p, t};

// Returns n + 1 from inside the loop, or 0 when the loop ends.
fn find(limit: u32) -> u32 {
    let _a = p("fixture.rs:4:4 find");
    t(10);
    let mut n = 0;
    while n < limit {
        t(11);
        if d() {
            t(12);
            return n + 1;
        }
        n += 1;
    }
    t(13);
    0
}

// The call of this function ends with `panic` when v is 2; the driver catches it.
fn check(v: u32) {
    let _a = p("fixture.rs:21:4 check");
    t(20);
    if v > 1 {
        t(21);
        panic!("too big");
    }
    t(22);
}

pub fn fixture() {
    let _a = p("fixture.rs:31:8 fixture");
    t(1);
    let v = find(2);
    check(v);
    t(9);
}
