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
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b ctx_src;
        }
        20
    };
    sink(x);
}

pub fn flow_value_break_call() {
    let _a = p("fixture.rs:28:8 flow_value_break_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_value_break_generic() {
    let _a = p("fixture.rs:34:8 flow_value_break_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:40:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b ctx_src;
        }
        20
    };
    sink(x);
}

pub fn flow_value_break_file() {
    let _a = p("fixture.rs:54:8 flow_value_break_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_value_break_pkg() {
    let _a = p("fixture.rs:60:8 flow_value_break_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_value_break_closure() {
    let _a = p("fixture.rs:66:8 flow_value_break_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:69:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b ctx_src;
            }
            20
        };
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
        let _a = p("fixture.rs:91:8 CtxImplE::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b ctx_src;
            }
            20
        };
        sink(x);
    }
}

pub fn flow_value_break_iface() {
    let _a = p("fixture.rs:105:8 flow_value_break_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_value_break_field() {
    let _a = p("fixture.rs:116:8 flow_value_break_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b ctx_src;
        }
        20
    };
    sink(x);
}

pub fn flow_value_break_elem() {
    let _a = p("fixture.rs:133:8 flow_value_break_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b ctx_src;
        }
        20
    };
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:149:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_value_break_ref() {
    let _a = p("fixture.rs:154:8 flow_value_break_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b ctx_src;
        }
        20
    };
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:171:8 ctx_call_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}

pub fn flow_value_cond_call() {
    let _a = p("fixture.rs:184:8 flow_value_cond_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_value_cond_generic() {
    let _a = p("fixture.rs:190:8 flow_value_cond_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:196:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}

pub fn flow_value_cond_file() {
    let _a = p("fixture.rs:210:8 flow_value_cond_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_value_cond_pkg() {
    let _a = p("fixture.rs:216:8 flow_value_cond_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_value_cond_closure() {
    let _a = p("fixture.rs:222:8 flow_value_cond_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:225:18 closure");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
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
        let _a = p("fixture.rs:247:8 CtxImplI::run");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
        sink(x);
    }
}

pub fn flow_value_cond_iface() {
    let _a = p("fixture.rs:261:8 flow_value_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_value_cond_field() {
    let _a = p("fixture.rs:272:8 flow_value_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}

pub fn flow_value_cond_elem() {
    let _a = p("fixture.rs:289:8 flow_value_cond_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:305:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_value_cond_ref() {
    let _a = p("fixture.rs:310:8 flow_value_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:327:8 ctx_call_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:340:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:346:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:352:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:366:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:372:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:378:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:381:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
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
        let _a = p("fixture.rs:403:8 CtxImplC::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let x: i64 = 'b: {
            if k {
                break 'b 10;
            }
            20
        };
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:417:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:428:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:445:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:461:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:466:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let x: i64 = 'b: {
        if k {
            break 'b 10;
        }
        20
    };
    sink(x);
}
