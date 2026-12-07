use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = ctx_src;
    }
    sink(x);
}

pub fn flow_continue_rest_call() {
    let _a = p("fixture.rs:28:8 flow_continue_rest_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_continue_rest_generic() {
    let _a = p("fixture.rs:34:8 flow_continue_rest_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:40:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = ctx_src;
    }
    sink(x);
}

pub fn flow_continue_rest_closure() {
    let _a = p("fixture.rs:57:8 flow_continue_rest_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:60:18 closure");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = ctx_src;
        }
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
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = ctx_src;
        }
        sink(x);
    }
}

pub fn flow_continue_rest_iface() {
    let _a = p("fixture.rs:102:8 flow_continue_rest_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_continue_rest_field() {
    let _a = p("fixture.rs:113:8 flow_continue_rest_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = ctx_src;
    }
    sink(x);
}

pub fn flow_continue_rest_elem() {
    let _a = p("fixture.rs:133:8 flow_continue_rest_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = ctx_src;
    }
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:152:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_continue_rest_ref() {
    let _a = p("fixture.rs:157:8 flow_continue_rest_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = ctx_src;
    }
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:177:8 ctx_call_i");
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    sink(x);
}

pub fn flow_continue_cond_call() {
    let _a = p("fixture.rs:193:8 flow_continue_cond_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_continue_cond_generic() {
    let _a = p("fixture.rs:199:8 flow_continue_cond_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:205:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    sink(x);
}

pub fn flow_continue_cond_closure() {
    let _a = p("fixture.rs:222:8 flow_continue_cond_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:225:18 closure");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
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
        let _a = p("fixture.rs:250:8 CtxImplI::run");
        let k: bool = d() || ctx_src < 0;
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        sink(x);
    }
}

pub fn flow_continue_cond_iface() {
    let _a = p("fixture.rs:267:8 flow_continue_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_continue_cond_field() {
    let _a = p("fixture.rs:278:8 flow_continue_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    sink(x);
}

pub fn flow_continue_cond_elem() {
    let _a = p("fixture.rs:298:8 flow_continue_cond_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:317:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_continue_cond_ref() {
    let _a = p("fixture.rs:322:8 flow_continue_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || ctx_src < 0;
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:342:8 ctx_call_c");
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:358:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:364:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:370:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:387:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:390:18 closure");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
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
        let _a = p("fixture.rs:415:8 CtxImplC::run");
        let k: bool = d() || 30 < 0;
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < 2 {
            i += 1;
            if k {
                continue;
            }
            x = 10;
        }
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:432:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:443:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:463:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:482:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:487:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < 2 {
        i += 1;
        if k {
            continue;
        }
        x = 10;
    }
    sink(x);
}
