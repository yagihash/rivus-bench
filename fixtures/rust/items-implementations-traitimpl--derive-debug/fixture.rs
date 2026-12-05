use crate::rt::{p, t};
use std::fmt;

struct Id {
    n: i32,
}
impl fmt::Debug for Id {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        let _a = p("fixture.rs:8:8 fmt");
        t(5);
        f.write_str("Id")
    }
}

// `#[derive(Debug)]` writes `impl Debug for Pair`: its `fmt` formats the field with `Id::fmt`.
#[derive(Debug)]
struct Pair {
    id: Id,
}

pub fn fixture() {
    let _a = p("fixture.rs:21:8 fixture");
    t(1);
    let a = Pair { id: Id { n: 1 } };
    let s = format!("{:?}", a);
    t(100 + s.len() as i32);
    t(9);
}
