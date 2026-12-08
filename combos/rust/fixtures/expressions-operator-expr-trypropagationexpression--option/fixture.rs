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
