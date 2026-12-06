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

use crate::rt::{sink, sink_string, source, source_string};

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
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:62:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: source() };
    let y = P { v: 20 };
    let z = P { v: 30 };
    println!("{}", x);
    println!("{:?}", y);
}

pub fn flow_debug() {
    let _a = p("fixture.rs:77:8 flow_debug");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:80:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:88:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:97:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let y = P { v: source() };
    let z = P { v: 30 };
    println!("{}", x);
    println!("{:?}", y);
}

pub fn flow_display_string() {
    let _a = p("fixture.rs:112:8 flow_display_string");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:115:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:123:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:132:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: source_string() };
    let y = P { v: "c20".to_string() };
    let z = P { v: "c30".to_string() };
    println!("{}", x);
    println!("{:?}", y);
}

pub fn flow_debug_string() {
    let _a = p("fixture.rs:147:8 flow_debug_string");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:150:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:158:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:167:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: "c10".to_string() };
    let y = P { v: source_string() };
    let z = P { v: "c30".to_string() };
    println!("{}", x);
    println!("{:?}", y);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:182:8 ctrl_1");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:185:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:193:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:202:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let y = P { v: 20 };
    let z = P { v: source() };
    println!("{}", x);
    println!("{:?}", y);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:217:8 ctrl_2");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:220:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:228:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:237:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: "c10".to_string() };
    let y = P { v: "c20".to_string() };
    let z = P { v: source_string() };
    println!("{}", x);
    println!("{:?}", y);
}
