use crate::rt::{d, p, scope, t};

// `scope` is the harness wrapper of `std::thread::scope`: the children of the scope that are not joined by hand are joined at its
// end, in the order they were spawned. One thread is alive at a time (a child is joined before the next spawn).
fn child() -> i32 {
    let _a = p("fixture.rs:5:4 child");
    t(10);
    1
}

fn last() -> i32 {
    let _a = p("fixture.rs:11:4 last");
    t(11);
    2
}

pub fn fixture() {
    let _a = p("fixture.rs:17:8 fixture");
    t(1);
    scope(|s| {
        let _a = p("fixture.rs:20:12 closure");
        t(2);
        let h = s.spawn(child);
        let r = h.join();
        if r.is_ok() {
            t(3);
        }
        if d() {
            let _l = s.spawn(last);
        }
        t(4);
    });
    t(9);
}
