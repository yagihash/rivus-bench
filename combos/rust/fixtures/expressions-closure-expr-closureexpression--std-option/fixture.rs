use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:21:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:25:30 closure");
        20
    });
    sink(r);
}

pub fn flow_map_arg_call() {
    let _a = p("fixture.rs:32:8 flow_map_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_map_arg_generic() {
    let _a = p("fixture.rs:38:8 flow_map_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:44:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:54:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:58:30 closure");
        20
    });
    sink(r);
}

pub fn flow_map_arg_closure() {
    let _a = p("fixture.rs:65:8 flow_map_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:68:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:77:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:81:34 closure");
            20
        });
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:97:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:106:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:110:34 closure");
            20
        });
        sink(r);
    }
}

pub fn flow_map_arg_iface() {
    let _a = p("fixture.rs:118:8 flow_map_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_map_arg_field() {
    let _a = p("fixture.rs:129:8 flow_map_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:142:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:146:30 closure");
        20
    });
    sink(r);
}

pub fn flow_map_arg_elem() {
    let _a = p("fixture.rs:153:8 flow_map_arg_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:165:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:169:30 closure");
        20
    });
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:176:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_map_arg_ref() {
    let _a = p("fixture.rs:181:8 flow_map_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:194:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:198:30 closure");
        20
    });
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:205:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:214:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:218:30 closure");
        20
    });
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:225:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:231:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:237:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:247:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:251:30 closure");
        20
    });
    sink(r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:258:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:261:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:270:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:274:34 closure");
            20
        });
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:290:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:299:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:303:34 closure");
            20
        });
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:311:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:322:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:335:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:339:30 closure");
        20
    });
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:346:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:358:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:362:30 closure");
        20
    });
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:369:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:374:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:387:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:391:30 closure");
        20
    });
    sink(r);
}
