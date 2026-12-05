use crate::rt::{d, p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
    // FnOnce: the closure moves what it captures out of itself, so it can be called once.
    let s = String::from("ab");
    let eat = || {
        let _a = p("fixture.rs:8:15 closure");
        t(2);
        let owned = s;
        if d() {
            t(3);
        }
        owned.len()
    };
    let n = eat();
    t(100 + n as i32);
    t(9);
}
