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

use crate::rt::{sink, sink_string, source, source_string};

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
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:64:12 fmt");
            let c = self.v.clone();
            rec(c);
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
    let _a = p("fixture.rs:79:8 flow_debug");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:83:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:91:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:99:12 fmt");
            let c = self.v.clone();
            rec(c);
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

pub fn flow_display_string() {
    let _a = p("fixture.rs:114:8 flow_display_string");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:118:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:126:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:134:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    let x = P { v: source_string() };
    let y = P { v: "c20".to_string() };
    let z = P { v: "c30".to_string() };
    let mut s = String::new();
    let r = write!(s, "{}", x);
    let q = write!(s, "{:?}", y);
}

pub fn flow_debug_string() {
    let _a = p("fixture.rs:149:8 flow_debug_string");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:153:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:161:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:169:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    let x = P { v: "c10".to_string() };
    let y = P { v: source_string() };
    let z = P { v: "c30".to_string() };
    let mut s = String::new();
    let r = write!(s, "{}", x);
    let q = write!(s, "{:?}", y);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:184:8 ctrl_1");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:188:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:196:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:204:12 fmt");
            let c = self.v.clone();
            rec(c);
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

pub fn ctrl_2() {
    let _a = p("fixture.rs:219:8 ctrl_2");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:223:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:231:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:239:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    let x = P { v: "c10".to_string() };
    let y = P { v: "c20".to_string() };
    let z = P { v: source_string() };
    let mut s = String::new();
    let r = write!(s, "{}", x);
    let q = write!(s, "{:?}", y);
}
