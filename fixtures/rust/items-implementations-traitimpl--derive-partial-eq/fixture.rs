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
