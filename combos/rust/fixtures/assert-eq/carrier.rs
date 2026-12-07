use crate::rt::{p, sink};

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
