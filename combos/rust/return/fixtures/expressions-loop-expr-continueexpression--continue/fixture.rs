use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    x
}

pub fn flow_continue_rest_call() {
    let _a = p("fixture.rs:28:8 flow_continue_rest_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_continue_rest_generic() {
    let _a = p("fixture.rs:35:8 flow_continue_rest_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:42:8 ctx_gen_e");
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
    x
}

pub fn flow_continue_rest_closure() {
    let _a = p("fixture.rs:59:8 flow_continue_rest_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:62:18 closure");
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
        x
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
        let _a = p("fixture.rs:88:8 CtxImplE::run");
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
        x
    }
}

pub fn flow_continue_rest_iface() {
    let _a = p("fixture.rs:105:8 flow_continue_rest_iface");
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
        let _a = p("fixture.rs:118:8 CtxBoxE::run");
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
        self.f = x;
    }
}

pub fn flow_continue_rest_field() {
    let _a = p("fixture.rs:135:8 flow_continue_rest_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:144:8 ctx_elem_e");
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
    [x]
}

pub fn flow_continue_rest_elem() {
    let _a = p("fixture.rs:160:8 flow_continue_rest_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:168:8 ctx_out_e");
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
    *ctx_o = x;
}

pub fn flow_continue_rest_ref() {
    let _a = p("fixture.rs:184:8 flow_continue_rest_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:193:8 ctx_call_i");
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
    x
}

pub fn flow_continue_cond_call() {
    let _a = p("fixture.rs:209:8 flow_continue_cond_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_continue_cond_generic() {
    let _a = p("fixture.rs:216:8 flow_continue_cond_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:223:8 ctx_gen_i");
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
    x
}

pub fn flow_continue_cond_closure() {
    let _a = p("fixture.rs:240:8 flow_continue_cond_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:243:18 closure");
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
        x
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
        let _a = p("fixture.rs:269:8 CtxImplI::run");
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
        x
    }
}

pub fn flow_continue_cond_iface() {
    let _a = p("fixture.rs:286:8 flow_continue_cond_iface");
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
        let _a = p("fixture.rs:299:8 CtxBoxI::run");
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
        self.f = x;
    }
}

pub fn flow_continue_cond_field() {
    let _a = p("fixture.rs:316:8 flow_continue_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:325:8 ctx_elem_i");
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
    [x]
}

pub fn flow_continue_cond_elem() {
    let _a = p("fixture.rs:341:8 flow_continue_cond_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:349:8 ctx_out_i");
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
    *ctx_o = x;
}

pub fn flow_continue_cond_ref() {
    let _a = p("fixture.rs:365:8 flow_continue_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:374:8 ctx_call_c");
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
    x
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:390:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:397:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:404:8 ctx_gen_c");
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
    x
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:421:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:424:18 closure");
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
        x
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
        let _a = p("fixture.rs:450:8 CtxImplC::run");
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
        x
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:467:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:480:8 CtxBoxC::run");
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
        self.f = x;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:497:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:506:8 ctx_elem_c");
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
    [x]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:522:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:530:8 ctx_out_c");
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
    *ctx_o = x;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:546:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
