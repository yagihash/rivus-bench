#![allow(dead_code, unused_imports, unused_variables)]

pub use rivus_bench_rt::rt; // a body that says `crate::rt::..` finds it here, as in the fixture's crate
use rivus_bench_rt::rt::{p, sink, sink_string};

pub fn ctx_xmod_e(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:6:8 ctx_xmod_e");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("lib/src/lib.rs:10:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("lib/src/lib.rs:18:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("lib/src/lib.rs:26:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: 20 };
    let z = P { v: 30 };
    let mut s = String::new();
    let r = write!(s, "{}", x);
    let q = write!(s, "{:?}", y);
}

pub fn ctx_xmod_c(ctx_src: i64) {
    let _a = p("lib/src/lib.rs:41:8 ctx_xmod_c");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("lib/src/lib.rs:45:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("lib/src/lib.rs:53:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("lib/src/lib.rs:61:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    let x = P { v: 10 };
    let y = P { v: 20 };
    let z = P { v: ctx_src };
    let mut s = String::new();
    let r = write!(s, "{}", x);
    let q = write!(s, "{:?}", y);
}

pub fn ctx_xmod_se(ctx_src: String) {
    let _a = p("lib/src/lib.rs:76:8 ctx_xmod_se");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("lib/src/lib.rs:80:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("lib/src/lib.rs:88:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("lib/src/lib.rs:96:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: "c20".to_string() };
    let z = P { v: "c30".to_string() };
    let mut s = String::new();
    let r = write!(s, "{}", x);
    let q = write!(s, "{:?}", y);
}

pub fn ctx_xmod_sc(ctx_src: String) {
    let _a = p("lib/src/lib.rs:111:8 ctx_xmod_sc");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("lib/src/lib.rs:115:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("lib/src/lib.rs:123:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("lib/src/lib.rs:131:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    let x = P { v: "c10".to_string() };
    let y = P { v: "c20".to_string() };
    let z = P { v: ctx_src };
    let mut s = String::new();
    let r = write!(s, "{}", x);
    let q = write!(s, "{:?}", y);
}
