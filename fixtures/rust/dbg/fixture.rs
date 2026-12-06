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

use crate::rt::{sink, sink_string, source, source_string};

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
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = source();
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: 30, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_debug() {
    let _a = p("fixture.rs:68:8 flow_dbg_debug");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:71:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:80:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = 10;
    let b: i64 = source();
    let x = P { v: a, tag: b };
    let z = P { v: 30, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_return_string() {
    let _a = p("fixture.rs:97:8 flow_dbg_return_string");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:100:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        tag: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:109:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = String::default();
    let a: String = source_string();
    let b: String = "c20".to_string();
    let x = P { v: a, tag: b };
    let z = P { v: "c30".to_string(), tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_debug_string() {
    let _a = p("fixture.rs:126:8 flow_dbg_debug_string");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:129:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        tag: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:138:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = String::default();
    let a: String = "c10".to_string();
    let b: String = source_string();
    let x = P { v: a, tag: b };
    let z = P { v: "c30".to_string(), tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:155:8 ctrl_1");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:158:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:167:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = 10;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: source(), tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:184:8 ctrl_2");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:187:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        tag: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:196:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = String::default();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let x = P { v: a, tag: b };
    let z = P { v: source_string(), tag: dz };
    let y = dbg!(x);
    rec(y.v);
}
