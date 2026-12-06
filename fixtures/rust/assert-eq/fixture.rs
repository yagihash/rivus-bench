use crate::rt::{d, p, t};

use std::fmt;

// `assert_eq!` compares with the `PartialEq::eq` of the fixture type, and on a difference formats both sides with its `Debug::fmt`.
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

impl PartialEq for P {
    fn eq(&self, o: &P) -> bool {
        let _a = p("fixture.rs:27:8 eq");
        t(12);
        self.v == o.v
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:34:8 fixture");
    t(1);
    let x = P { v: 1 };
    let y = P { v: if d() { 1 } else { 2 } };
    assert_eq!(x, y);
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_eq_left() {
    let _a = p("fixture.rs:47:8 flow_eq_left");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:50:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:59:12 fmt");
            rec(self.d);
            f.write_str("P")
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:66:12 eq");
            rec(self.v + o.v);
            self.v == o.v
        }
    }
    let x = P { v: source(), d: 30 };
    let y = P { v: 20, d: 0 };
    let z = P { v: 40, d: 0 };
    assert_eq!(x, y);
}

pub fn flow_eq_right() {
    let _a = p("fixture.rs:78:8 flow_eq_right");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:81:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:90:12 fmt");
            rec(self.d);
            f.write_str("P")
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:97:12 eq");
            rec(self.v + o.v);
            self.v == o.v
        }
    }
    let x = P { v: 10, d: 30 };
    let y = P { v: source(), d: 0 };
    let z = P { v: 40, d: 0 };
    assert_eq!(x, y);
}

pub fn flow_debug_message() {
    let _a = p("fixture.rs:109:8 flow_debug_message");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:112:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:121:12 fmt");
            rec(self.d);
            f.write_str("P")
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:128:12 eq");
            rec(self.v + o.v);
            self.v == o.v
        }
    }
    let x = P { v: 10, d: source() };
    let y = P { v: 20, d: 0 };
    let z = P { v: 40, d: 0 };
    assert_eq!(x, y);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:140:8 ctrl_1");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:143:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:152:12 fmt");
            rec(self.d);
            f.write_str("P")
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:159:12 eq");
            rec(self.v + o.v);
            self.v == o.v
        }
    }
    let x = P { v: 10, d: 30 };
    let y = P { v: 20, d: 0 };
    let z = P { v: source(), d: 0 };
    assert_eq!(x, y);
}
