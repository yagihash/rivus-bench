use crate::rt::{p, t};

use std::fmt;

// `dbg!` formats its argument with the `Debug::fmt` of the fixture type.
struct P {
    v: i32,
}

impl fmt::Display for P {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        let _a = p("fixture.rs:11:8 fmt");
        t(10);
        f.write_str("P")
    }
}

impl fmt::Debug for P {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        let _a = p("fixture.rs:19:8 fmt");
        t(11);
        f.write_str("P")
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:26:8 fixture");
    t(1);
    let x = P { v: 1 };
    let y = dbg!(x);
    t(9);
    let _ = y;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_dbg_return() {
    let _a = p("fixture.rs:39:8 flow_dbg_return");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:42:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:51:12 fmt");
            rec(self.tag);
            f.write_str("P")
        }
    }
    let x = P { v: source(), tag: 20 };
    let z = P { v: 30, tag: 0 };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_debug() {
    let _a = p("fixture.rs:63:8 flow_dbg_debug");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:66:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:75:12 fmt");
            rec(self.tag);
            f.write_str("P")
        }
    }
    let x = P { v: 10, tag: source() };
    let z = P { v: 30, tag: 0 };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:87:8 ctrl_1");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:90:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:99:12 fmt");
            rec(self.tag);
            f.write_str("P")
        }
    }
    let x = P { v: 10, tag: 20 };
    let z = P { v: source(), tag: 0 };
    let y = dbg!(x);
    rec(y.v);
}
