use crate::rt::{p, t};

struct Counter {
    n: i32,
}

// An inherent impl: an associated constant, an associated function (no `self`, called as `Counter::new`)
// and a method (called on a value).
impl Counter {
    const START: i32 = 10;

    fn new() -> Counter {
        let _a = p("fixture.rs:12:8 new");
        t(5);
        Counter { n: Counter::START }
    }

    fn get(&self) -> i32 {
        let _a = p("fixture.rs:18:8 get");
        t(6);
        self.n
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:25:8 fixture");
    t(1);
    let c = Counter::new();
    let v = c.get();
    t(100 + v);
    t(9);
}
