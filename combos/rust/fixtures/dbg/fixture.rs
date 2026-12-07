use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:18:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:27:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: 30, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_return_call() {
    let _a = p("fixture.rs:44:8 flow_dbg_return_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_dbg_return_generic() {
    let _a = p("fixture.rs:50:8 flow_dbg_return_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:56:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:60:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:69:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: 30, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_return_file() {
    let _a = p("fixture.rs:86:8 flow_dbg_return_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_dbg_return_pkg() {
    let _a = p("fixture.rs:92:8 flow_dbg_return_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_dbg_return_closure() {
    let _a = p("fixture.rs:98:8 flow_dbg_return_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:101:18 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:104:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:113:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: 30, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:139:8 CtxImplE::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:142:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:151:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: 30, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn flow_dbg_return_iface() {
    let _a = p("fixture.rs:169:8 flow_dbg_return_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_dbg_return_field() {
    let _a = p("fixture.rs:180:8 flow_dbg_return_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:187:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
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
    let dz = i64::default();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: 30, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn flow_dbg_return_elem() {
    let _a = p("fixture.rs:213:8 flow_dbg_return_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:219:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:228:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: 30, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:245:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_dbg_return_ref() {
    let _a = p("fixture.rs:250:8 flow_dbg_return_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:257:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:266:12 fmt");
            let s = self.tag.to_string();
            let c = self.tag.clone();
            rec(c);
            f.write_str(&s)
        }
    }
    let dz = i64::default();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let x = P { v: a, tag: b };
    let z = P { v: 30, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:283:8 ctx_call_c");
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:286:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:295:12 fmt");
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
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:312:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:318:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:324:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:328:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:337:12 fmt");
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
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:354:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:360:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:366:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:369:18 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:372:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:381:16 fmt");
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
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:407:8 CtxImplC::run");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:410:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:419:16 fmt");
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
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:437:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:448:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:455:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:464:12 fmt");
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
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:481:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:487:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:496:12 fmt");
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
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:513:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:518:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    use std::fmt;
    fn rec(v: i64) {
        let _a = p("fixture.rs:525:8 rec");
        sink(v);
    }
    struct P {
        v: i64,
        tag: i64,
    }
    impl fmt::Debug for P {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            let _a = p("fixture.rs:534:12 fmt");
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
    let z = P { v: ctx_src, tag: dz };
    let y = dbg!(x);
    rec(y.v);
}
