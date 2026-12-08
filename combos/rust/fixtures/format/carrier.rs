use crate::rt::{p, sink, sink_string};

pub fn ctx_file_e(ctx_src: i64) {
    let _a = p("carrier.rs:3:8 ctx_file_e");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("carrier.rs:6:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:14:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:23:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: 20 };
    let z = P { v: 30 };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:38:8 ctx_file_c");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("carrier.rs:41:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:49:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:58:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let y = P { v: 20 };
    let z = P { v: ctx_src };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:73:8 ctx_file_se");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("carrier.rs:76:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:84:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:93:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let y = P { v: "c20".to_string() };
    let z = P { v: "c30".to_string() };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:108:8 ctx_file_sc");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("carrier.rs:111:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:119:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:128:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: "c10".to_string() };
    let y = P { v: "c20".to_string() };
    let z = P { v: ctx_src };
    let s = format!("{}", x);
    let t = format!("{:?}", y);
}
