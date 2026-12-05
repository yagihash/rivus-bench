use crate::rt::{d, p, t};

use std::fmt;

// `println!` formats its arguments through `Display::fmt` and `Debug::fmt` of the fixture type: std's formatting
// machinery calls the impls written here, and the source has no call to them.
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
    println!("{}", x);
    if d() {
        println!("{:?}", x);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_display() {
    let _a = p("fixture.rs:42:8 flow_display");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:45:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:53:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:60:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    let x = P { v: source() };
    let y = P { v: 20 };
    let z = P { v: 30 };
    println!("{}", x);
    println!("{:?}", y);
}

pub fn flow_debug() {
    let _a = p("fixture.rs:73:8 flow_debug");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:76:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:84:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:91:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    let x = P { v: 10 };
    let y = P { v: source() };
    let z = P { v: 30 };
    println!("{}", x);
    println!("{:?}", y);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:104:8 ctrl_1");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:107:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:115:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:122:12 fmt");
            rec(self.v);
            f.write_str("P")
        }
    }
    let x = P { v: 10 };
    let y = P { v: 20 };
    let z = P { v: source() };
    println!("{}", x);
    println!("{:?}", y);
}
