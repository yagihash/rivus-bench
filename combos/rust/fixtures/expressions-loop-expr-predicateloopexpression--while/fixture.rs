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
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_body_call() {
    let _a = p("fixture.rs:29:8 flow_while_body_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_while_body_generic() {
    let _a = p("fixture.rs:35:8 flow_while_body_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:41:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_body_closure() {
    let _a = p("fixture.rs:59:8 flow_while_body_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:62:18 closure");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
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
        let _a = p("fixture.rs:88:8 CtxImplE::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = ctx_src;
            i += 1;
        }
        sink(x);
    }
}

pub fn flow_while_body_iface() {
    let _a = p("fixture.rs:106:8 flow_while_body_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_while_body_field() {
    let _a = p("fixture.rs:117:8 flow_while_body_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_body_elem() {
    let _a = p("fixture.rs:138:8 flow_while_body_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:158:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_while_body_ref() {
    let _a = p("fixture.rs:163:8 flow_while_body_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = ctx_src;
        i += 1;
    }
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:184:8 ctx_call_i");
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_cond_call() {
    let _a = p("fixture.rs:201:8 flow_while_cond_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_while_cond_generic() {
    let _a = p("fixture.rs:207:8 flow_while_cond_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:213:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_cond_closure() {
    let _a = p("fixture.rs:231:8 flow_while_cond_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:234:18 closure");
        let n: i64 = if d() || ctx_src < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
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
        let _a = p("fixture.rs:260:8 CtxImplI::run");
        let n: i64 = if d() || ctx_src < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
        }
        sink(x);
    }
}

pub fn flow_while_cond_iface() {
    let _a = p("fixture.rs:278:8 flow_while_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_while_cond_field() {
    let _a = p("fixture.rs:289:8 flow_while_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn flow_while_cond_elem() {
    let _a = p("fixture.rs:310:8 flow_while_cond_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:330:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_while_cond_ref() {
    let _a = p("fixture.rs:335:8 flow_while_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let n: i64 = if d() || ctx_src < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = 40;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:356:8 ctx_call_c");
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:373:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:379:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:385:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:403:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:406:18 closure");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < n {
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
        let _a = p("fixture.rs:432:8 CtxImplC::run");
        let n: i64 = if d() || 30 < 0 {
            0
        } else {
            2
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        while i < n {
            x = 10;
            i += 1;
        }
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:450:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:461:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:482:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:502:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:507:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let n: i64 = if d() || 30 < 0 {
        0
    } else {
        2
    };
    let mut x: i64 = 20;
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    while i < n {
        x = 10;
        i += 1;
    }
    sink(x);
}
