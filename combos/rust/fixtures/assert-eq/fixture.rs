use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:18:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:27:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:36:12 eq");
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

pub fn flow_eq_left_call() {
    let _a = p("fixture.rs:55:8 flow_eq_left_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_eq_left_generic() {
    let _a = p("fixture.rs:61:8 flow_eq_left_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:67:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:71:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:80:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:89:12 eq");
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

pub fn flow_eq_left_file() {
    let _a = p("fixture.rs:108:8 flow_eq_left_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_eq_left_pkg() {
    let _a = p("fixture.rs:114:8 flow_eq_left_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_eq_left_closure() {
    let _a = p("fixture.rs:120:8 flow_eq_left_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:123:18 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:126:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            d: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:135:16 fmt");
                let s = self.d.to_string();
                let c = self.d.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl PartialEq for P {
            fn eq(&self, o: &P) -> bool {
                let _a = p("fixture.rs:144:16 eq");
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
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:172:8 CtxImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:175:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            d: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:184:16 fmt");
                let s = self.d.to_string();
                let c = self.d.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl PartialEq for P {
            fn eq(&self, o: &P) -> bool {
                let _a = p("fixture.rs:193:16 eq");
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
}

pub fn flow_eq_left_iface() {
    let _a = p("fixture.rs:213:8 flow_eq_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_eq_left_field() {
    let _a = p("fixture.rs:224:8 flow_eq_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:231:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:240:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:249:12 eq");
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

pub fn flow_eq_left_elem() {
    let _a = p("fixture.rs:268:8 flow_eq_left_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:274:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:283:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:292:12 eq");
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

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:311:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_eq_left_ref() {
    let _a = p("fixture.rs:316:8 flow_eq_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:323:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:332:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:341:12 eq");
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

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:360:8 ctx_call_c");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:363:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:372:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:381:12 eq");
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

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:400:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:406:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:412:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:416:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:425:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:434:12 eq");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:453:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:459:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:465:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:468:18 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:471:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            d: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:480:16 fmt");
                let s = self.d.to_string();
                let c = self.d.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl PartialEq for P {
            fn eq(&self, o: &P) -> bool {
                let _a = p("fixture.rs:489:16 eq");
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
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:517:8 CtxImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:520:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            d: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:529:16 fmt");
                let s = self.d.to_string();
                let c = self.d.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl PartialEq for P {
            fn eq(&self, o: &P) -> bool {
                let _a = p("fixture.rs:538:16 eq");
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
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:558:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:569:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:576:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:585:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:594:12 eq");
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

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:613:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:619:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:628:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:637:12 eq");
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

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:656:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:661:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:668:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        d: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:677:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:686:12 eq");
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

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:705:8 ctx_call_se");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:708:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:717:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:726:12 eq");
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

pub fn flow_eq_left_string_call() {
    let _a = p("fixture.rs:745:8 flow_eq_left_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_eq_left_string_generic() {
    let _a = p("fixture.rs:751:8 flow_eq_left_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:757:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:761:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:770:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:779:12 eq");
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

pub fn flow_eq_left_string_file() {
    let _a = p("fixture.rs:798:8 flow_eq_left_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_eq_left_string_pkg() {
    let _a = p("fixture.rs:804:8 flow_eq_left_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_eq_left_string_closure() {
    let _a = p("fixture.rs:810:8 flow_eq_left_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:813:18 closure");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:816:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            d: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:825:16 fmt");
                let s = self.d.to_string();
                let c = self.d.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl PartialEq for P {
            fn eq(&self, o: &P) -> bool {
                let _a = p("fixture.rs:834:16 eq");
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
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:862:8 CtxImplSE::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:865:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            d: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:874:16 fmt");
                let s = self.d.to_string();
                let c = self.d.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl PartialEq for P {
            fn eq(&self, o: &P) -> bool {
                let _a = p("fixture.rs:883:16 eq");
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
}

pub fn flow_eq_left_string_iface() {
    let _a = p("fixture.rs:903:8 flow_eq_left_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_eq_left_string_field() {
    let _a = p("fixture.rs:914:8 flow_eq_left_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:921:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:930:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:939:12 eq");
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

pub fn flow_eq_left_string_elem() {
    let _a = p("fixture.rs:958:8 flow_eq_left_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:964:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:973:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:982:12 eq");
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

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1001:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_eq_left_string_ref() {
    let _a = p("fixture.rs:1006:8 flow_eq_left_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1013:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1022:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:1031:12 eq");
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

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:1050:8 ctx_call_sc");
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1053:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1062:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:1071:12 eq");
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

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1090:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1096:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1102:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1106:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1115:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:1124:12 eq");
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

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1143:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1149:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1155:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1158:18 closure");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1161:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            d: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1170:16 fmt");
                let s = self.d.to_string();
                let c = self.d.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl PartialEq for P {
            fn eq(&self, o: &P) -> bool {
                let _a = p("fixture.rs:1179:16 eq");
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
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1207:8 CtxImplSC::run");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:1210:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            d: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:1219:16 fmt");
                let s = self.d.to_string();
                let c = self.d.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl PartialEq for P {
            fn eq(&self, o: &P) -> bool {
                let _a = p("fixture.rs:1228:16 eq");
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
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1248:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1259:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1266:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1275:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:1284:12 eq");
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

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1303:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1309:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1318:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:1327:12 eq");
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

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1346:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1351:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: String) {
        let _a = p("fixture.rs:1358:8 rec");
        sink_string(v);
    }
    struct P {
        v: String,
        d: String,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:1367:12 fmt");
            let s = self.d.to_string();
            let c = self.d.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl PartialEq for P {
        fn eq(&self, o: &P) -> bool {
            let _a = p("fixture.rs:1376:12 eq");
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
