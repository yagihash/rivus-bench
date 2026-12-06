use crate::rt::{p, t};

struct Id {
    n: i32,
}
impl PartialEq for Id {
    fn eq(&self, other: &Id) -> bool {
        let _a = p("fixture.rs:7:8 eq");
        t(5);
        self.n == other.n
    }
}

// `#[derive(PartialEq)]` writes `impl PartialEq for Pair`: its `eq` calls `Id::eq` for the field.
#[derive(PartialEq)]
struct Pair {
    id: Id,
}

pub fn fixture() {
    let _a = p("fixture.rs:20:8 fixture");
    t(1);
    let a = Pair { id: Id { n: 1 } };
    let b = Pair { id: Id { n: 1 } };
    let same = a == b;
    t(100 + same as i32);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

struct FlIgn(i64);

impl PartialEq for FlIgn {
    fn eq(&self, _o: &FlIgn) -> bool {
        let _a = p("fixture.rs:37:8 eq");
        true
    }
}

#[derive(PartialEq)]
struct FlP { v: i64, k: FlIgn }

pub fn flow_left() {
    let _a = p("fixture.rs:46:8 flow_left");
    let ku: i64 = 30;
    let a = FlP { v: source() & 1, k: FlIgn(ku) };
    let b = FlP { v: 20 & 1, k: FlIgn(ku) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn flow_right() {
    let _a = p("fixture.rs:56:8 flow_right");
    let ku: i64 = 30;
    let a = FlP { v: 10 & 1, k: FlIgn(ku) };
    let b = FlP { v: source() & 1, k: FlIgn(ku) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:66:8 ctrl_1");
    let ku: i64 = source();
    let a = FlP { v: 10 & 1, k: FlIgn(ku) };
    let b = FlP { v: 20 & 1, k: FlIgn(ku) };
    let eq = a == b;
    let r = eq as i64;
    sink(r);
}
