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

use crate::rt::{sink, sink_string, source, source_string};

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
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:68:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = i64::default();
    let dw = i64::default();
    let a: i64 = source();
    let c: i64 = 30;
    let x = P { v: a, d: c };
    let y = P { v: 20, d: dz };
    let z = P { v: 40, d: dw };
    assert_eq!(x, y);
}

pub fn flow_eq_right() {
    let _a = p("fixture.rs:87:8 flow_eq_right");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:90:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:99:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:108:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = i64::default();
    let dw = i64::default();
    let a: i64 = 10;
    let c: i64 = 30;
    let x = P { v: a, d: c };
    let y = P { v: source(), d: dz };
    let z = P { v: 40, d: dw };
    assert_eq!(x, y);
}

pub fn flow_debug_message() {
    let _a = p("fixture.rs:127:8 flow_debug_message");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:130:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:139:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:148:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = i64::default();
    let dw = i64::default();
    let a: i64 = 10;
    let c: i64 = source();
    let x = P { v: a, d: c };
    let y = P { v: 20, d: dz };
    let z = P { v: 40, d: dw };
    assert_eq!(x, y);
}

pub fn flow_eq_left_string() {
    let _a = p("fixture.rs:167:8 flow_eq_left_string");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:170:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:179:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:188:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = String::default();
    let dw = String::default();
    let a: String = source_string();
    let c: String = "c30".to_string();
    let x = P { v: a, d: c };
    let y = P { v: "c20".to_string(), d: dz };
    let z = P { v: "c40".to_string(), d: dw };
    assert_eq!(x, y);
}

pub fn flow_eq_right_string() {
    let _a = p("fixture.rs:207:8 flow_eq_right_string");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:210:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:219:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:228:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = String::default();
    let dw = String::default();
    let a: String = "c10".to_string();
    let c: String = "c30".to_string();
    let x = P { v: a, d: c };
    let y = P { v: source_string(), d: dz };
    let z = P { v: "c40".to_string(), d: dw };
    assert_eq!(x, y);
}

pub fn flow_debug_message_string() {
    let _a = p("fixture.rs:247:8 flow_debug_message_string");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:250:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:259:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:268:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = String::default();
    let dw = String::default();
    let a: String = "c10".to_string();
    let c: String = source_string();
    let x = P { v: a, d: c };
    let y = P { v: "c20".to_string(), d: dz };
    let z = P { v: "c40".to_string(), d: dw };
    assert_eq!(x, y);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:287:8 ctrl_1");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:290:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:299:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:308:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = i64::default();
    let dw = i64::default();
    let a: i64 = 10;
    let c: i64 = 30;
    let x = P { v: a, d: c };
    let y = P { v: 20, d: dz };
    let z = P { v: source(), d: dw };
    assert_eq!(x, y);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:327:8 ctrl_2");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:330:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:339:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:348:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = String::default();
    let dw = String::default();
    let a: String = "c10".to_string();
    let c: String = "c30".to_string();
    let x = P { v: a, d: c };
    let y = P { v: "c20".to_string(), d: dz };
    let z = P { v: source_string(), d: dw };
    assert_eq!(x, y);
}
