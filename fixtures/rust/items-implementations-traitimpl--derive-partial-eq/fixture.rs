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

pub fn flow_derive_eq_left() {
    let _a = p("fixture.rs:34:8 flow_derive_eq_left");
    struct Id {
        n: i64,
    }
    impl PartialEq for Id {
        fn eq(&self, other: &Id) -> bool {
            let _a = p("fixture.rs:40:12 eq");
            sink(self.n + other.n);
            true
        }
    }
    #[derive(PartialEq)]
    struct Pair {
        id: Id,
    }
    let a = Pair { id: Id { n: source() } };
    let b = Pair { id: Id { n: 20 } };
    let u: i64 = 30;
    let same = a == b;
}

pub fn flow_derive_eq_right() {
    let _a = p("fixture.rs:56:8 flow_derive_eq_right");
    struct Id {
        n: i64,
    }
    impl PartialEq for Id {
        fn eq(&self, other: &Id) -> bool {
            let _a = p("fixture.rs:62:12 eq");
            sink(self.n + other.n);
            true
        }
    }
    #[derive(PartialEq)]
    struct Pair {
        id: Id,
    }
    let a = Pair { id: Id { n: 10 } };
    let b = Pair { id: Id { n: source() } };
    let u: i64 = 30;
    let same = a == b;
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:78:8 ctrl_1");
    struct Id {
        n: i64,
    }
    impl PartialEq for Id {
        fn eq(&self, other: &Id) -> bool {
            let _a = p("fixture.rs:84:12 eq");
            sink(self.n + other.n);
            true
        }
    }
    #[derive(PartialEq)]
    struct Pair {
        id: Id,
    }
    let a = Pair { id: Id { n: 10 } };
    let b = Pair { id: Id { n: 20 } };
    let u: i64 = source();
    let same = a == b;
}
