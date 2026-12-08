use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    out
}

pub fn flow_try_some_call() {
    let _a = p("fixture.rs:36:8 flow_try_some_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_try_some_generic() {
    let _a = p("fixture.rs:43:8 flow_try_some_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:50:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:53:8 conv");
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
    out
}

pub fn flow_try_some_closure() {
    let _a = p("fixture.rs:75:8 flow_try_some_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:78:18 closure");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:80:12 conv");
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
        out
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:112:8 CtxImplE::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:114:12 conv");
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
        out
    }
}

pub fn flow_try_some_iface() {
    let _a = p("fixture.rs:137:8 flow_try_some_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:150:8 CtxBoxE::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:152:12 conv");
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
        self.f = out;
    }
}

pub fn flow_try_some_field() {
    let _a = p("fixture.rs:175:8 flow_try_some_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:184:8 ctx_elem_e");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:186:8 conv");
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
    [out]
}

pub fn flow_try_some_elem() {
    let _a = p("fixture.rs:208:8 flow_try_some_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:216:8 ctx_out_e");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:218:8 conv");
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
    *ctx_o = out;
}

pub fn flow_try_some_ref() {
    let _a = p("fixture.rs:240:8 flow_try_some_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:249:8 ctx_call_i");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:251:8 conv");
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
    out
}

pub fn flow_try_none_call() {
    let _a = p("fixture.rs:273:8 flow_try_none_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_try_none_generic() {
    let _a = p("fixture.rs:280:8 flow_try_none_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:287:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:290:8 conv");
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
    out
}

pub fn flow_try_none_closure() {
    let _a = p("fixture.rs:312:8 flow_try_none_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:315:18 closure");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:317:12 conv");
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
        out
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:349:8 CtxImplI::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:351:12 conv");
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
        out
    }
}

pub fn flow_try_none_iface() {
    let _a = p("fixture.rs:374:8 flow_try_none_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxI {
    f: i64,
}

impl CtxBoxI {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:387:8 CtxBoxI::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:389:12 conv");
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
        self.f = out;
    }
}

pub fn flow_try_none_field() {
    let _a = p("fixture.rs:412:8 flow_try_none_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:421:8 ctx_elem_i");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:423:8 conv");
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
    [out]
}

pub fn flow_try_none_elem() {
    let _a = p("fixture.rs:445:8 flow_try_none_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:453:8 ctx_out_i");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:455:8 conv");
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
    *ctx_o = out;
}

pub fn flow_try_none_ref() {
    let _a = p("fixture.rs:477:8 flow_try_none_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:486:8 ctx_call_c");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:488:8 conv");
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
    out
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:510:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:517:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:524:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:527:8 conv");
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
    out
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:549:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:552:18 closure");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:554:12 conv");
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
        out
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:586:8 CtxImplC::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:588:12 conv");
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
        out
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:611:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:624:8 CtxBoxC::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:626:12 conv");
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
        self.f = out;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:649:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:658:8 ctx_elem_c");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:660:8 conv");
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
    [out]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:682:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:690:8 ctx_out_c");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:692:8 conv");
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
    *ctx_o = out;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:714:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
