use crate::rt::{d, p, t};

// `#[inline]` is a hint to the optimizer and, with `(always)` or `(never)`, a stronger one. It changes no result and no order of calls, so the
// truth is the same as without it. In a debug build `(always)` is inlined and `(never)` is not, which is the one case where the machine code differs, and the
// probe sees the same function at the same position either way: the table shows that by having the three forms next to a call that the truth finds.
#[inline(always)]
fn double(x: i32) -> i32 {
    let _a = p("fixture.rs:7:4 double");
    t(x);
    x * 2
}

pub fn fixture() {
    let _a = p("fixture.rs:13:8 fixture");
    t(1);
    let a = double(2);
    if d() {
        double(a);
    }
    t(9);
}
