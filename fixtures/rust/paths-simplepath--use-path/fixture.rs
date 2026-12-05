use crate::rt::{p, t};

mod inner {
    use crate::rt::{p, t};

    pub fn call() -> i32 {
        let _a = p("fixture.rs:6:12 call");
        t(5);
        1
    }
}

use self::inner::call;

pub fn fixture() {
    let _a = p("fixture.rs:15:8 fixture");
    t(1);
    let v = call();
    t(100 + v);
    t(9);
}
