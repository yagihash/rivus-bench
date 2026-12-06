use crate::rt::{d, p, t};

use std::fmt;

// `assert!` with a message formats it with the `Display::fmt` of the fixture type only when the condition is false.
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
    assert!(d(), "{} failed", x);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_display() {
    let _a = p("fixture.rs:38:8 flow_display");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:41:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:49:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:56:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    let x = P { v: source() };
    let z = P { v: 20 };
    assert!(d(), "{} failed", x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:67:8 ctrl_1");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:70:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:78:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:85:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    let x = P { v: 10 };
    let z = P { v: source() };
    assert!(d(), "{} failed", x);
}
