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
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:58:12 fmt");
            f.write_str("P")
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:64:12 eq");
            rec(self.v + o.v);
            self.v == o.v
        }
    }
    let x = P { v: source() };
    let y = P { v: 20 };
    let z = P { v: 30 };
    assert_eq!(x, y);
}

pub fn flow_eq_right() {
    let _a = p("fixture.rs:76:8 flow_eq_right");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:79:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:87:12 fmt");
            f.write_str("P")
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:93:12 eq");
            rec(self.v + o.v);
            self.v == o.v
        }
    }
    let x = P { v: 10 };
    let y = P { v: source() };
    let z = P { v: 30 };
    assert_eq!(x, y);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:105:8 ctrl_1");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:108:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:116:12 fmt");
            f.write_str("P")
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:122:12 eq");
            rec(self.v + o.v);
            self.v == o.v
        }
    }
    let x = P { v: 10 };
    let y = P { v: 20 };
    let z = P { v: source() };
    assert_eq!(x, y);
}
