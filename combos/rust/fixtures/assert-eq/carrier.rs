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
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:15:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("carrier.rs:24:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = i64::default();
    let dw = i64::default();
    let a: i64 = ctx_src;
    let c: i64 = 30;
    let x = P { v: a, d: c };
    let y = P { v: 20, d: dz };
    let z = P { v: 40, d: dw };
    assert_eq!(x, y);
}

pub fn ctx_file_c(ctx_src: i64) {
    let _a = p("carrier.rs:43:8 ctx_file_c");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("carrier.rs:46:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:55:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("carrier.rs:64:12 eq");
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
    let z = P { v: ctx_src, d: dw };
    assert_eq!(x, y);
}

pub fn ctx_file_se(ctx_src: String) {
    let _a = p("carrier.rs:83:8 ctx_file_se");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("carrier.rs:86:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:95:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("carrier.rs:104:12 eq");
            let c = self.v.clone();
            rec(c);
            let c2 = o.v.clone();
            rec(c2);
            self.v == o.v
        }
    }
    let dz = String::default();
    let dw = String::default();
    let a: String = ctx_src;
    let c: String = "c30".to_string();
    let x = P { v: a, d: c };
    let y = P { v: "c20".to_string(), d: dz };
    let z = P { v: "c40".to_string(), d: dw };
    assert_eq!(x, y);
}

pub fn ctx_file_sc(ctx_src: String) {
    let _a = p("carrier.rs:123:8 ctx_file_sc");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("carrier.rs:126:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("carrier.rs:135:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("carrier.rs:144:12 eq");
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
    let z = P { v: ctx_src, d: dw };
    assert_eq!(x, y);
}
