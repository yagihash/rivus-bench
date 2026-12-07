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
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_then_call() {
    let _a = p("fixture.rs:26:8 flow_if_then_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_if_then_generic() {
    let _a = p("fixture.rs:32:8 flow_if_then_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:38:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_then_file() {
    let _a = p("fixture.rs:50:8 flow_if_then_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_if_then_pkg() {
    let _a = p("fixture.rs:56:8 flow_if_then_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_if_then_closure() {
    let _a = p("fixture.rs:62:8 flow_if_then_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:65:18 closure");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:85:8 CtxImplE::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_if_then_iface() {
    let _a = p("fixture.rs:97:8 flow_if_then_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_if_then_field() {
    let _a = p("fixture.rs:108:8 flow_if_then_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_then_elem() {
    let _a = p("fixture.rs:123:8 flow_if_then_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:137:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_if_then_ref() {
    let _a = p("fixture.rs:142:8 flow_if_then_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:157:8 ctx_call_i");
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_cond_call() {
    let _a = p("fixture.rs:168:8 flow_if_cond_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_if_cond_generic() {
    let _a = p("fixture.rs:174:8 flow_if_cond_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:180:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_cond_file() {
    let _a = p("fixture.rs:192:8 flow_if_cond_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_if_cond_pkg() {
    let _a = p("fixture.rs:198:8 flow_if_cond_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_if_cond_closure() {
    let _a = p("fixture.rs:204:8 flow_if_cond_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:207:18 closure");
        let x: i64 = if d() || ctx_src < 0 {
            10
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:227:8 CtxImplI::run");
        let x: i64 = if d() || ctx_src < 0 {
            10
        } else {
            20
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_if_cond_iface() {
    let _a = p("fixture.rs:239:8 flow_if_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_if_cond_field() {
    let _a = p("fixture.rs:250:8 flow_if_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_if_cond_elem() {
    let _a = p("fixture.rs:265:8 flow_if_cond_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:279:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_if_cond_ref() {
    let _a = p("fixture.rs:284:8 flow_if_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64 = if d() || ctx_src < 0 {
        10
    } else {
        20
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:299:8 ctx_call_c");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:310:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:316:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:322:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:334:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:340:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:346:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:349:18 closure");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:369:8 CtxImplC::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:381:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:392:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:407:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:421:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:426:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    sink(x);
}
