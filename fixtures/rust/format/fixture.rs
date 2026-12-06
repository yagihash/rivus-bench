use crate::rt::{d, p, t};

use std::fmt;

// `format!` builds a String with the `Display::fmt` and `Debug::fmt` of the fixture type; no call to them is written.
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
    let a = format!("{}", x);
    let mut b = String::new();
    if d() {
        b = format!("{:?}", x);
    }
    if a != b {
        t(2);
    } else {
        t(3);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_display() {
    let _a = p("fixture.rs:47:8 flow_display");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:50:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:58:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:65:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    let x = P { v: source() };
    let y = P { v: 20 };
    let z = P { v: 30 };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn flow_debug() {
    let _a = p("fixture.rs:78:8 flow_debug");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:81:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:89:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:96:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    let x = P { v: 10 };
    let y = P { v: source() };
    let z = P { v: 30 };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:109:8 ctrl_1");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:112:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:120:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:127:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    let x = P { v: 10 };
    let y = P { v: 20 };
    let z = P { v: source() };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}
