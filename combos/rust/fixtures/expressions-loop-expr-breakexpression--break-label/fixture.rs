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
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_label_outer_call() {
    let _a = p("fixture.rs:31:8 flow_label_outer_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_label_outer_generic() {
    let _a = p("fixture.rs:37:8 flow_label_outer_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:43:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_label_outer_closure() {
    let _a = p("fixture.rs:63:8 flow_label_outer_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:66:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = ctx_src;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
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
        let _a = p("fixture.rs:94:8 CtxImplE::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = ctx_src;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        sink(x);
    }
}

pub fn flow_label_outer_iface() {
    let _a = p("fixture.rs:114:8 flow_label_outer_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_label_outer_field() {
    let _a = p("fixture.rs:125:8 flow_label_outer_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_label_outer_elem() {
    let _a = p("fixture.rs:148:8 flow_label_outer_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:170:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_label_outer_ref() {
    let _a = p("fixture.rs:175:8 flow_label_outer_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:198:8 ctx_call_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_label_cond_call() {
    let _a = p("fixture.rs:217:8 flow_label_cond_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_label_cond_generic() {
    let _a = p("fixture.rs:223:8 flow_label_cond_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:229:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_label_cond_closure() {
    let _a = p("fixture.rs:249:8 flow_label_cond_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:252:18 closure");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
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
        let _a = p("fixture.rs:280:8 CtxImplI::run");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        sink(x);
    }
}

pub fn flow_label_cond_iface() {
    let _a = p("fixture.rs:300:8 flow_label_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_label_cond_field() {
    let _a = p("fixture.rs:311:8 flow_label_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_label_cond_elem() {
    let _a = p("fixture.rs:334:8 flow_label_cond_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:356:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_label_cond_ref() {
    let _a = p("fixture.rs:361:8 flow_label_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:384:8 ctx_call_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:403:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:409:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:415:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:435:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:438:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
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
        let _a = p("fixture.rs:466:8 CtxImplC::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:486:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:497:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:520:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:542:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:547:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}
