use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:17:8 conv");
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
    let _a = p("fixture.rs:39:8 flow_try_some_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_try_some_generic() {
    let _a = p("fixture.rs:45:8 flow_try_some_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:51:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:54:8 conv");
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

pub fn flow_try_some_file() {
    let _a = p("fixture.rs:76:8 flow_try_some_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_try_some_pkg() {
    let _a = p("fixture.rs:82:8 flow_try_some_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_try_some_closure() {
    let _a = p("fixture.rs:88:8 flow_try_some_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:91:18 closure");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:93:12 conv");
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
        let _a = p("fixture.rs:124:8 CtxImplE::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:126:12 conv");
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
    let _a = p("fixture.rs:149:8 flow_try_some_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_try_some_field() {
    let _a = p("fixture.rs:160:8 flow_try_some_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:166:8 conv");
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
    let _a = p("fixture.rs:188:8 flow_try_some_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:193:8 conv");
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
    let _a = p("fixture.rs:215:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_try_some_ref() {
    let _a = p("fixture.rs:220:8 flow_try_some_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:226:8 conv");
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
    let _a = p("fixture.rs:248:8 ctx_call_i");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:250:8 conv");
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
    let _a = p("fixture.rs:272:8 flow_try_none_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_try_none_generic() {
    let _a = p("fixture.rs:278:8 flow_try_none_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:284:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:287:8 conv");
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

pub fn flow_try_none_file() {
    let _a = p("fixture.rs:309:8 flow_try_none_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_try_none_pkg() {
    let _a = p("fixture.rs:315:8 flow_try_none_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_try_none_closure() {
    let _a = p("fixture.rs:321:8 flow_try_none_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:324:18 closure");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:326:12 conv");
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
        let _a = p("fixture.rs:357:8 CtxImplI::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:359:12 conv");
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
    let _a = p("fixture.rs:382:8 flow_try_none_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_try_none_field() {
    let _a = p("fixture.rs:393:8 flow_try_none_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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

pub fn flow_try_none_elem() {
    let _a = p("fixture.rs:421:8 flow_try_none_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:426:8 conv");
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
    let _a = p("fixture.rs:448:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_try_none_ref() {
    let _a = p("fixture.rs:453:8 flow_try_none_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:459:8 conv");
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
    let _a = p("fixture.rs:481:8 ctx_call_c");
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:483:8 conv");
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
    let _a = p("fixture.rs:505:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:511:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:517:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:520:8 conv");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:542:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:548:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:554:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:557:18 closure");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:559:12 conv");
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
        let _a = p("fixture.rs:590:8 CtxImplC::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:592:12 conv");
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
    let _a = p("fixture.rs:615:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:626:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:632:8 conv");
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
    let _a = p("fixture.rs:654:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
        let _a = p("fixture.rs:659:8 conv");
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
    let _a = p("fixture.rs:681:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:686:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
    sink(out);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:714:8 ctx_call_se");
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:716:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = ctx_src;
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = "c30".to_string();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn flow_try_some_string_call() {
    let _a = p("fixture.rs:738:8 flow_try_some_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_try_some_string_generic() {
    let _a = p("fixture.rs:744:8 flow_try_some_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:750:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:753:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = ctx_src;
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = "c30".to_string();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn flow_try_some_string_file() {
    let _a = p("fixture.rs:775:8 flow_try_some_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_try_some_string_pkg() {
    let _a = p("fixture.rs:781:8 flow_try_some_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_try_some_string_closure() {
    let _a = p("fixture.rs:787:8 flow_try_some_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:790:18 closure");
        fn conv(o: Option<String>, w: &mut String) -> Option<String> {
            let _a = p("fixture.rs:792:12 conv");
            let v = o?;
            *w = "mark".to_string();
            Some(v)
        }
        let a: String = ctx_src;
        let o: Option<String> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: String = String::new();
        let _u: String = "c30".to_string();
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink_string(out);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:823:8 CtxImplSE::run");
        fn conv(o: Option<String>, w: &mut String) -> Option<String> {
            let _a = p("fixture.rs:825:12 conv");
            let v = o?;
            *w = "mark".to_string();
            Some(v)
        }
        let a: String = ctx_src;
        let o: Option<String> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: String = String::new();
        let _u: String = "c30".to_string();
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink_string(out);
    }
}

pub fn flow_try_some_string_iface() {
    let _a = p("fixture.rs:848:8 flow_try_some_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_try_some_string_field() {
    let _a = p("fixture.rs:859:8 flow_try_some_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:865:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = ctx_src;
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = "c30".to_string();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn flow_try_some_string_elem() {
    let _a = p("fixture.rs:887:8 flow_try_some_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:892:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = ctx_src;
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = "c30".to_string();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:914:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_try_some_string_ref() {
    let _a = p("fixture.rs:919:8 flow_try_some_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:925:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = ctx_src;
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = "c30".to_string();
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:947:8 ctx_call_sc");
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:949:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:971:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:977:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:983:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:986:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1008:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1014:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1020:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1023:18 closure");
        fn conv(o: Option<String>, w: &mut String) -> Option<String> {
            let _a = p("fixture.rs:1025:12 conv");
            let v = o?;
            *w = "mark".to_string();
            Some(v)
        }
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: String = String::new();
        let _u: String = ctx_src;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink_string(out);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1056:8 CtxImplSC::run");
        fn conv(o: Option<String>, w: &mut String) -> Option<String> {
            let _a = p("fixture.rs:1058:12 conv");
            let v = o?;
            *w = "mark".to_string();
            Some(v)
        }
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: String = String::new();
        let _u: String = ctx_src;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink_string(out);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1081:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1092:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:1098:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1120:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:1125:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1147:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1152:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn conv(o: Option<String>, w: &mut String) -> Option<String> {
        let _a = p("fixture.rs:1158:8 conv");
        let v = o?;
        *w = "mark".to_string();
        Some(v)
    }
    let a: String = "c10".to_string();
    let o: Option<String> = if d() || 20 < 0 {
        None
    } else {
        Some(a)
    };
    let mut w: String = String::new();
    let _u: String = ctx_src;
    let r = conv(o, &mut w);
    let out = match r {
        Some(v) => if crate::rt::d() { v } else { w },
        None => w,
    };
    sink_string(out);
}

pub fn flow_try_some_bound() {
    let _a = p("fixture.rs:1180:8 flow_try_some_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1186:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1198:8 CtxBoundImplE::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:1200:12 conv");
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

pub fn flow_try_some_impl_arg() {
    let _a = p("fixture.rs:1223:8 flow_try_some_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1229:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1241:8 CtxImplArgImplE::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:1243:12 conv");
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

pub fn flow_try_some_impl_ret() {
    let _a = p("fixture.rs:1266:8 flow_try_some_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1273:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1285:8 CtxMakeImplE::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:1287:12 conv");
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

pub fn flow_try_some_bound_dyn() {
    let _a = p("fixture.rs:1310:8 flow_try_some_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1316:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1328:8 CtxDynImplE::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:1330:12 conv");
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

pub fn flow_try_none_bound() {
    let _a = p("fixture.rs:1353:8 flow_try_none_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1359:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1371:8 CtxBoundImplI::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:1373:12 conv");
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

pub fn flow_try_none_impl_arg() {
    let _a = p("fixture.rs:1396:8 flow_try_none_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:1402:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1414:8 CtxImplArgImplI::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:1416:12 conv");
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

pub fn flow_try_none_impl_ret() {
    let _a = p("fixture.rs:1439:8 flow_try_none_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:1446:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1458:8 CtxMakeImplI::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:1460:12 conv");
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

pub fn flow_try_none_bound_dyn() {
    let _a = p("fixture.rs:1483:8 flow_try_none_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:1489:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1501:8 CtxDynImplI::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:1503:12 conv");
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

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1526:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1532:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1544:8 CtxBoundImplC::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:1546:12 conv");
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

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1569:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1575:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1587:8 CtxImplArgImplC::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:1589:12 conv");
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

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1612:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1619:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1631:8 CtxMakeImplC::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:1633:12 conv");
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

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1656:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1662:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1674:8 CtxDynImplC::run");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:1676:12 conv");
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

pub fn flow_try_some_string_bound() {
    let _a = p("fixture.rs:1699:8 flow_try_some_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1705:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1717:8 CtxBoundImplSE::run");
        fn conv(o: Option<String>, w: &mut String) -> Option<String> {
            let _a = p("fixture.rs:1719:12 conv");
            let v = o?;
            *w = "mark".to_string();
            Some(v)
        }
        let a: String = ctx_src;
        let o: Option<String> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: String = String::new();
        let _u: String = "c30".to_string();
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink_string(out);
    }
}

pub fn flow_try_some_string_impl_arg() {
    let _a = p("fixture.rs:1742:8 flow_try_some_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1748:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1760:8 CtxImplArgImplSE::run");
        fn conv(o: Option<String>, w: &mut String) -> Option<String> {
            let _a = p("fixture.rs:1762:12 conv");
            let v = o?;
            *w = "mark".to_string();
            Some(v)
        }
        let a: String = ctx_src;
        let o: Option<String> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: String = String::new();
        let _u: String = "c30".to_string();
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink_string(out);
    }
}

pub fn flow_try_some_string_impl_ret() {
    let _a = p("fixture.rs:1785:8 flow_try_some_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1792:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1804:8 CtxMakeImplSE::run");
        fn conv(o: Option<String>, w: &mut String) -> Option<String> {
            let _a = p("fixture.rs:1806:12 conv");
            let v = o?;
            *w = "mark".to_string();
            Some(v)
        }
        let a: String = ctx_src;
        let o: Option<String> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: String = String::new();
        let _u: String = "c30".to_string();
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink_string(out);
    }
}

pub fn flow_try_some_string_bound_dyn() {
    let _a = p("fixture.rs:1829:8 flow_try_some_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1835:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1847:8 CtxDynImplSE::run");
        fn conv(o: Option<String>, w: &mut String) -> Option<String> {
            let _a = p("fixture.rs:1849:12 conv");
            let v = o?;
            *w = "mark".to_string();
            Some(v)
        }
        let a: String = ctx_src;
        let o: Option<String> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: String = String::new();
        let _u: String = "c30".to_string();
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink_string(out);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1872:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1878:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1890:8 CtxBoundImplSC::run");
        fn conv(o: Option<String>, w: &mut String) -> Option<String> {
            let _a = p("fixture.rs:1892:12 conv");
            let v = o?;
            *w = "mark".to_string();
            Some(v)
        }
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: String = String::new();
        let _u: String = ctx_src;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink_string(out);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1915:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1921:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1933:8 CtxImplArgImplSC::run");
        fn conv(o: Option<String>, w: &mut String) -> Option<String> {
            let _a = p("fixture.rs:1935:12 conv");
            let v = o?;
            *w = "mark".to_string();
            Some(v)
        }
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: String = String::new();
        let _u: String = ctx_src;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink_string(out);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1958:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1965:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1977:8 CtxMakeImplSC::run");
        fn conv(o: Option<String>, w: &mut String) -> Option<String> {
            let _a = p("fixture.rs:1979:12 conv");
            let v = o?;
            *w = "mark".to_string();
            Some(v)
        }
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: String = String::new();
        let _u: String = ctx_src;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink_string(out);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:2002:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:2008:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2020:8 CtxDynImplSC::run");
        fn conv(o: Option<String>, w: &mut String) -> Option<String> {
            let _a = p("fixture.rs:2022:12 conv");
            let v = o?;
            *w = "mark".to_string();
            Some(v)
        }
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: String = String::new();
        let _u: String = ctx_src;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        sink_string(out);
    }
}
