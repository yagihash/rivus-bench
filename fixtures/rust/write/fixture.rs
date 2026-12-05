use crate::rt::{d, p, t};

use std::fmt;
use std::fmt::Write; // trait in scope

// `write!` into a String calls the `Display::fmt` / `Debug::fmt` of the fixture type.
struct P {
    v: i32,
}

impl fmt::Display for P {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        let _a = p("fixture.rs:12:8 fmt");
        t(10);
        f.write_str("P")
    }
}

impl fmt::Debug for P {
    fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
        let _a = p("fixture.rs:20:8 fmt");
        t(11);
        f.write_str("P")
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:27:8 fixture");
    t(1);
    let x = P { v: 1 };
    let mut s = String::new();
    let _r = write!(s, "{}", x);
    if d() {
        let _q = write!(s, "{:?}", x);
    }
    t(2);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_display() {
    let _a = p("fixture.rs:44:8 flow_display");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:48:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:56:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:63:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    let x = P { v: source() };
    let y = P { v: 20 };
    let z = P { v: 30 };
    let mut s = String::new();
    let r = write!(s, "{}", x);
    let q = write!(s, "{:?}", y);
}

pub fn flow_debug() {
    let _a = p("fixture.rs:77:8 flow_debug");
    use std::fmt::Write;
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
    let mut s = String::new();
    let r = write!(s, "{}", x);
    let q = write!(s, "{:?}", y);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:110:8 ctrl_1");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:114:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:122:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:129:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    let x = P { v: 10 };
    let y = P { v: 20 };
    let z = P { v: source() };
    let mut s = String::new();
    let r = write!(s, "{}", x);
    let q = write!(s, "{:?}", y);
}
