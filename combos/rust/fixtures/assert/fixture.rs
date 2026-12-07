use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:18:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:26:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:35:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let z = P { v: 20 };
    assert!(d(), "{} failed", x);
}

pub fn flow_display_call() {
    let _a = p("fixture.rs:48:8 flow_display_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_display_generic() {
    let _a = p("fixture.rs:54:8 flow_display_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:60:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:64:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:72:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:81:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let z = P { v: 20 };
    assert!(d(), "{} failed", x);
}

pub fn flow_display_file() {
    let _a = p("fixture.rs:94:8 flow_display_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_display_pkg() {
    let _a = p("fixture.rs:100:8 flow_display_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_display_closure() {
    let _a = p("fixture.rs:106:8 flow_display_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:109:18 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:112:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:120:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:129:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: 20 };
        assert!(d(), "{} failed", x);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:151:8 CtxImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:154:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:162:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:171:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: ctx_src };
        let z = P { v: 20 };
        assert!(d(), "{} failed", x);
    }
}

pub fn flow_display_iface() {
    let _a = p("fixture.rs:185:8 flow_display_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_display_field() {
    let _a = p("fixture.rs:196:8 flow_display_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:203:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:211:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:220:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let z = P { v: 20 };
    assert!(d(), "{} failed", x);
}

pub fn flow_display_elem() {
    let _a = p("fixture.rs:233:8 flow_display_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:239:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:247:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:256:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let z = P { v: 20 };
    assert!(d(), "{} failed", x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:269:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_display_ref() {
    let _a = p("fixture.rs:274:8 flow_display_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:281:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:289:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:298:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: ctx_src };
    let z = P { v: 20 };
    assert!(d(), "{} failed", x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:311:8 ctx_call_c");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:314:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:322:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:331:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:344:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:350:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:356:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:360:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:368:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:377:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:390:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:396:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:402:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:405:18 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:408:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:416:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:425:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: 10 };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:447:8 CtxImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:450:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:458:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:467:16 fmt");
                let s = self.v.to_string();
                let c = self.v.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let x = P { v: 10 };
        let z = P { v: ctx_src };
        assert!(d(), "{} failed", x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:481:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:492:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:499:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:507:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:516:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:529:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:535:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:543:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:552:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:565:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:570:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:577:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:585:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:594:12 fmt");
            let s = self.v.to_string();
            let c = self.v.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let x = P { v: 10 };
    let z = P { v: ctx_src };
    assert!(d(), "{} failed", x);
}
