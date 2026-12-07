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
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) => v,
        None => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_move_bind_call() {
    let _a = p("fixture.rs:31:8 flow_move_bind_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_move_bind_generic() {
    let _a = p("fixture.rs:37:8 flow_move_bind_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:43:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) => v,
        None => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_move_bind_file() {
    let _a = p("fixture.rs:60:8 flow_move_bind_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_move_bind_pkg() {
    let _a = p("fixture.rs:66:8 flow_move_bind_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_move_bind_closure() {
    let _a = p("fixture.rs:72:8 flow_move_bind_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:75:18 closure");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let x: i64 = match o {
            Some(v) => v,
            None => 20,
        };
        let _u: i64 = 30;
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
        let _a = p("fixture.rs:100:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let x: i64 = match o {
            Some(v) => v,
            None => 20,
        };
        let _u: i64 = 30;
        sink(x);
    }
}

pub fn flow_move_bind_iface() {
    let _a = p("fixture.rs:117:8 flow_move_bind_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_move_bind_field() {
    let _a = p("fixture.rs:128:8 flow_move_bind_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) => v,
        None => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_move_bind_elem() {
    let _a = p("fixture.rs:148:8 flow_move_bind_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) => v,
        None => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:167:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_move_bind_ref() {
    let _a = p("fixture.rs:172:8 flow_move_bind_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) => v,
        None => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:192:8 ctx_call_c");
    let a: i64 = 10;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) => v,
        None => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:208:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:214:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:220:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) => v,
        None => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:237:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:243:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:249:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:252:18 closure");
        let a: i64 = 10;
        let o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let x: i64 = match o {
            Some(v) => v,
            None => 20,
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
        let _a = p("fixture.rs:277:8 CtxImplC::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let x: i64 = match o {
            Some(v) => v,
            None => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:294:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:305:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) => v,
        None => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:325:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) => v,
        None => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:344:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:349:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(v) => v,
        None => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}
