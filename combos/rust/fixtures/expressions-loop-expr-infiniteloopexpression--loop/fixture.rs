use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn flow_loop_body_call() {
    let _a = p("fixture.rs:32:8 flow_loop_body_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_loop_body_generic() {
    let _a = p("fixture.rs:38:8 flow_loop_body_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:44:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn flow_loop_body_closure() {
    let _a = p("fixture.rs:65:8 flow_loop_body_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:68:18 closure");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = ctx_src;
            i += 1;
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
        let _a = p("fixture.rs:97:8 CtxImplE::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = ctx_src;
            i += 1;
        }
        sink(x);
    }
}

pub fn flow_loop_body_iface() {
    let _a = p("fixture.rs:118:8 flow_loop_body_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_loop_body_field() {
    let _a = p("fixture.rs:129:8 flow_loop_body_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn flow_loop_body_elem() {
    let _a = p("fixture.rs:153:8 flow_loop_body_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:176:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_loop_body_ref() {
    let _a = p("fixture.rs:181:8 flow_loop_body_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:205:8 ctx_call_i");
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_loop_exit_call() {
    let _a = p("fixture.rs:225:8 flow_loop_exit_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_loop_exit_generic() {
    let _a = p("fixture.rs:231:8 flow_loop_exit_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:237:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_loop_exit_closure() {
    let _a = p("fixture.rs:258:8 flow_loop_exit_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:261:18 closure");
        let n: i64 = if d() || ctx_src < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = 10;
            i += 1;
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
        let _a = p("fixture.rs:290:8 CtxImplI::run");
        let n: i64 = if d() || ctx_src < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = 10;
            i += 1;
        }
        sink(x);
    }
}

pub fn flow_loop_exit_iface() {
    let _a = p("fixture.rs:311:8 flow_loop_exit_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_loop_exit_field() {
    let _a = p("fixture.rs:322:8 flow_loop_exit_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_loop_exit_elem() {
    let _a = p("fixture.rs:346:8 flow_loop_exit_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:369:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_loop_exit_ref() {
    let _a = p("fixture.rs:374:8 flow_loop_exit_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:398:8 ctx_call_c");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:418:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:424:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:430:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:451:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:454:18 closure");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = 10;
            i += 1;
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
        let _a = p("fixture.rs:483:8 CtxImplC::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            1
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        loop {
            if i >= n {
                break;
            }
            x = 10;
            i += 1;
        }
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:504:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:515:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:539:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:562:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:567:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        1
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    loop {
        if i >= n {
            break;
        }
        x = 10;
        i += 1;
    }
    sink(x);
}
