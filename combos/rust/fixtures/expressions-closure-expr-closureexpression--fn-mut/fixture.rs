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
    let mut total: i64 = 20;
    let u: i64 = 30;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:19:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = ctx_src;
    bump(a);
    sink(total);
}

pub fn flow_arg_into_capture_call() {
    let _a = p("fixture.rs:30:8 flow_arg_into_capture_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_arg_into_capture_generic() {
    let _a = p("fixture.rs:36:8 flow_arg_into_capture_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:42:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let mut total: i64 = 20;
    let u: i64 = 30;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:47:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = ctx_src;
    bump(a);
    sink(total);
}

pub fn flow_arg_into_capture_file() {
    let _a = p("fixture.rs:58:8 flow_arg_into_capture_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_arg_into_capture_pkg() {
    let _a = p("fixture.rs:64:8 flow_arg_into_capture_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_arg_into_capture_closure() {
    let _a = p("fixture.rs:70:8 flow_arg_into_capture_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:73:18 closure");
        let mut total: i64 = 20;
        let u: i64 = 30;
        let mut bump = |by: i64| {
            let _a = p("fixture.rs:77:24 closure");
            if crate::rt::d() {
                total = by;
            }
        };
        let a: i64 = ctx_src;
        bump(a);
        sink(total);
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
        let mut total: i64 = 20;
        let u: i64 = 30;
        let mut bump = |by: i64| {
            let _a = p("fixture.rs:101:24 closure");
            if crate::rt::d() {
                total = by;
            }
        };
        let a: i64 = ctx_src;
        bump(a);
        sink(total);
    }
}

pub fn flow_arg_into_capture_iface() {
    let _a = p("fixture.rs:113:8 flow_arg_into_capture_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_arg_into_capture_field() {
    let _a = p("fixture.rs:124:8 flow_arg_into_capture_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut total: i64 = 20;
    let u: i64 = 30;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:132:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = ctx_src;
    bump(a);
    sink(total);
}

pub fn flow_arg_into_capture_elem() {
    let _a = p("fixture.rs:143:8 flow_arg_into_capture_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut total: i64 = 20;
    let u: i64 = 30;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:150:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = ctx_src;
    bump(a);
    sink(total);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:161:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_arg_into_capture_ref() {
    let _a = p("fixture.rs:166:8 flow_arg_into_capture_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut total: i64 = 20;
    let u: i64 = 30;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:174:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = ctx_src;
    bump(a);
    sink(total);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:185:8 ctx_call_c");
    let mut total: i64 = 20;
    let u: i64 = ctx_src;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:189:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = 10;
    bump(a);
    sink(total);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:200:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:206:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:212:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let mut total: i64 = 20;
    let u: i64 = ctx_src;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:217:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = 10;
    bump(a);
    sink(total);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:228:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:234:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:240:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:243:18 closure");
        let mut total: i64 = 20;
        let u: i64 = ctx_src;
        let mut bump = |by: i64| {
            let _a = p("fixture.rs:247:24 closure");
            if crate::rt::d() {
                total = by;
            }
        };
        let a: i64 = 10;
        bump(a);
        sink(total);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:267:8 CtxImplC::run");
        let mut total: i64 = 20;
        let u: i64 = ctx_src;
        let mut bump = |by: i64| {
            let _a = p("fixture.rs:271:24 closure");
            if crate::rt::d() {
                total = by;
            }
        };
        let a: i64 = 10;
        bump(a);
        sink(total);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:283:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:294:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut total: i64 = 20;
    let u: i64 = ctx_src;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:302:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = 10;
    bump(a);
    sink(total);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:313:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut total: i64 = 20;
    let u: i64 = ctx_src;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:320:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = 10;
    bump(a);
    sink(total);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:331:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:336:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut total: i64 = 20;
    let u: i64 = ctx_src;
    let mut bump = |by: i64| {
        let _a = p("fixture.rs:344:20 closure");
        if crate::rt::d() {
            total = by;
        }
    };
    let a: i64 = 10;
    bump(a);
    sink(total);
}
