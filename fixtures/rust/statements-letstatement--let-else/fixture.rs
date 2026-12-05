use crate::rt::{d, p, t};

fn pick(ok: bool) -> Option<i32> {
    let _a = p("fixture.rs:3:4 pick");
    if ok { Some(5) } else { None }
}

pub fn fixture() {
    let _a = p("fixture.rs:8:8 fixture");
    t(1);
    // The pattern is refutable: when it does not match, the `else` block runs and has to diverge.
    let r = pick(d());
    let Some(x) = r else {
        t(2);
        return;
    };
    t(x);
    t(9);
}
