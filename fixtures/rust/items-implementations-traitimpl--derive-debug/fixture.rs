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

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_derive_debug() {
    let _a = p("fixture.rs:34:8 flow_derive_debug");
    use std::fmt;
    struct Id {
        n: i64,
    }
    impl fmt::Debug for Id {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:41:12 fmt");
            sink(self.n);
            f.write_str("Id")
        }
    }
    #[derive(Debug)]
    struct Pair {
        id: Id,
    }
    let a = Pair { id: Id { n: source() } };
    let b = Pair { id: Id { n: 20 } };
    let s = format!("{:?}", a);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:56:8 ctrl_1");
    use std::fmt;
    struct Id {
        n: i64,
    }
    impl fmt::Debug for Id {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:63:12 fmt");
            sink(self.n);
            f.write_str("Id")
        }
    }
    #[derive(Debug)]
    struct Pair {
        id: Id,
    }
    let a = Pair { id: Id { n: 10 } };
    let b = Pair { id: Id { n: source() } };
    let s = format!("{:?}", a);
}
