use crate::rt::{d, p, t};

use std::fmt;

// `panic!` with a format string formats its message with the `Display::fmt` of the fixture type.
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
    if d() {
        panic!("{} went wrong", x);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_display() {
    let _a = p("fixture.rs:40:8 flow_display");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:43:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:51:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:58:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    let x = P { v: source() };
    let z = P { v: 20 };
    panic!("{} went wrong", x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:69:8 ctrl_1");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:72:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:80:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:87:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    let x = P { v: 10 };
    let z = P { v: source() };
    panic!("{} went wrong", x);
}
