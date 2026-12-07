use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:14:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_some_call() {
    let _a = p("fixture.rs:36:8 flow_try_some_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_try_some_generic() {
    let _a = p("fixture.rs:42:8 flow_try_some_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:48:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:51:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_some_closure() {
    let _a = p("fixture.rs:73:8 flow_try_some_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:76:18 closure");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:78:12 conv");
            let v = o?;
            *w = -5;
            Some(v)
        }
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: i64 = 0;
        let _u: i64 = 30;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink(out);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:109:8 CtxImplE::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:111:12 conv");
            let v = o?;
            *w = -5;
            Some(v)
        }
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: i64 = 0;
        let _u: i64 = 30;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink(out);
    }
}

pub fn flow_try_some_iface() {
    let _a = p("fixture.rs:134:8 flow_try_some_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_try_some_field() {
    let _a = p("fixture.rs:145:8 flow_try_some_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:151:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_some_elem() {
    let _a = p("fixture.rs:173:8 flow_try_some_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:178:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:200:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_try_some_ref() {
    let _a = p("fixture.rs:205:8 flow_try_some_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:211:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:233:8 ctx_call_i");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:235:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_none_call() {
    let _a = p("fixture.rs:257:8 flow_try_none_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_try_none_generic() {
    let _a = p("fixture.rs:263:8 flow_try_none_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:269:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:272:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_none_closure() {
    let _a = p("fixture.rs:294:8 flow_try_none_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:297:18 closure");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:299:12 conv");
            let v = o?;
            *w = -5;
            Some(v)
        }
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: i64 = 0;
        let _u: i64 = 30;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink(out);
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:330:8 CtxImplI::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:332:12 conv");
            let v = o?;
            *w = -5;
            Some(v)
        }
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: i64 = 0;
        let _u: i64 = 30;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink(out);
    }
}

pub fn flow_try_none_iface() {
    let _a = p("fixture.rs:355:8 flow_try_none_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_try_none_field() {
    let _a = p("fixture.rs:366:8 flow_try_none_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:372:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn flow_try_none_elem() {
    let _a = p("fixture.rs:394:8 flow_try_none_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:399:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:421:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_try_none_ref() {
    let _a = p("fixture.rs:426:8 flow_try_none_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:432:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || ctx_src < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = 30;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:454:8 ctx_call_c");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:456:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:478:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:484:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:490:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:493:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:515:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:518:18 closure");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:520:12 conv");
            let v = o?;
            *w = -5;
            Some(v)
        }
        let a: i64 = 10;
        let o: Option<i64> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: i64 = 0;
        let _u: i64 = ctx_src;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink(out);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:551:8 CtxImplC::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:553:12 conv");
            let v = o?;
            *w = -5;
            Some(v)
        }
        let a: i64 = 10;
        let o: Option<i64> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: i64 = 0;
        let _u: i64 = ctx_src;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink(out);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:576:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:587:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:593:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:615:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:620:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:642:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:647:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:653:8 conv");
        let v = o?;
        *w = -5;
        Some(v)
    }
    let a: i64 = 10;
    let o: Option<i64> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: i64 = 0;
    let _u: i64 = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink(out);
}
