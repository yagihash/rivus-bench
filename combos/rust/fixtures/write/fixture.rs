use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:16:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:24:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:32:12 fmt");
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

pub fn flow_display_call() {
    let _a = p("fixture.rs:47:8 flow_display_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_display_generic() {
    let _a = p("fixture.rs:53:8 flow_display_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:59:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt::Write;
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
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:80:12 fmt");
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

pub fn flow_display_closure() {
    let _a = p("fixture.rs:95:8 flow_display_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:98:18 closure");
        use std::fmt::Write;
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:102:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:110:16 fmt");
                let c = self.v.clone();
                rec(c);
                f.write_str("P")
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:118:16 fmt");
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
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:142:8 CtxImplE::run");
        use std::fmt::Write;
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:146:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:154:16 fmt");
                let c = self.v.clone();
                rec(c);
                f.write_str("P")
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:162:16 fmt");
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
}

pub fn flow_display_iface() {
    let _a = p("fixture.rs:178:8 flow_display_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_display_field() {
    let _a = p("fixture.rs:189:8 flow_display_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:197:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:205:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:213:12 fmt");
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

pub fn flow_display_elem() {
    let _a = p("fixture.rs:228:8 flow_display_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:235:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:243:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:251:12 fmt");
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

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:266:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_display_ref() {
    let _a = p("fixture.rs:271:8 flow_display_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:279:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:287:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:295:12 fmt");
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

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:310:8 ctx_call_c");
    use std::fmt::Write;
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
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:330:12 fmt");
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

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:345:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:351:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:357:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:362:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:370:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:378:12 fmt");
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:393:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:396:18 closure");
        use std::fmt::Write;
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:400:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:408:16 fmt");
                let c = self.v.clone();
                rec(c);
                f.write_str("P")
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:416:16 fmt");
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
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:440:8 CtxImplC::run");
        use std::fmt::Write;
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:444:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:452:16 fmt");
                let c = self.v.clone();
                rec(c);
                f.write_str("P")
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:460:16 fmt");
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
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:476:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:487:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:495:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:503:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:511:12 fmt");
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

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:526:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt::Write;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:533:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
    }
    impl fmt::Display for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:541:12 fmt");
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:549:12 fmt");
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

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:564:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:569:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt::Write;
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
            let c = self.v.clone();
            rec(c);
            f.write_str("P")
        }
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:593:12 fmt");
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
