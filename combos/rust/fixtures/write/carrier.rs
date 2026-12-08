use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("carrier.rs:7:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:15:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:23:12 fmt");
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

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:38:8 ctx_file_c");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("carrier.rs:42:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:50:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:58:12 fmt");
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

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:73:8 ctx_file_se");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("carrier.rs:77:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:85:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:93:12 fmt");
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

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:108:8 ctx_file_sc");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("carrier.rs:112:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:120:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:128:12 fmt");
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
