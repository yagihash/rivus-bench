use crate::rt::{p, t};

struct Id {
    n: i32,
}
impl Clone for Id {
    fn clone(&self) -> Id {
        let _a = p("fixture.rs:7:8 clone");
        t(5);
        Id { n: self.n }
    }
}

// `#[derive(Clone)]` writes `impl Clone for Pair` for us: its `clone` calls `Id::clone` for the field.
#[derive(Clone)]
struct Pair {
    id: Id,
}

pub fn fixture() {
    let _a = p("fixture.rs:20:8 fixture");
    t(1);
    let a = Pair { id: Id { n: 1 } };
    let b = a.clone();
    t(100 + b.id.n);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_derive_clone() {
    let _a = p("fixture.rs:33:8 flow_derive_clone");
    struct Id {
        n: i64,
    }
    impl Clone for Id {
        fn clone(&self) -> Id {
            let _a = p("fixture.rs:39:12 clone");
            Id { n: self.n }
        }
    }
    #[derive(Clone)]
    struct Pair {
        id: Id,
        other: Id,
    }
    let a = Pair { id: Id { n: source() }, other: Id { n: 20 } };
    let b = a.clone();
    let r = b.id.n;
    sink(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:55:8 ctrl_1");
    struct Id {
        n: i64,
    }
    impl Clone for Id {
        fn clone(&self) -> Id {
            let _a = p("fixture.rs:61:12 clone");
            Id { n: self.n }
        }
    }
    #[derive(Clone)]
    struct Pair {
        id: Id,
        other: Id,
    }
    let a = Pair { id: Id { n: 10 }, other: Id { n: source() } };
    let b = a.clone();
    let r = b.id.n;
    sink(r);
}
