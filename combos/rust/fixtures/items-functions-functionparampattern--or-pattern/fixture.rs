use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

fn flow_ok_arm_call_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:15:4 flow_ok_arm_call_open");
    x
}

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:23:8 ctx_call_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_call_open(v);
    sink(r);
}

pub fn flow_ok_arm_call() {
    let _a = p("fixture.rs:38:8 flow_ok_arm_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

fn flow_ok_arm_generic_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:44:4 flow_ok_arm_generic_open");
    x
}

pub fn flow_ok_arm_generic() {
    let _a = p("fixture.rs:52:8 flow_ok_arm_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:58:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_generic_open(v);
    sink(r);
}

pub fn flow_ok_arm_file() {
    let _a = p("fixture.rs:74:8 flow_ok_arm_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_ok_arm_pkg() {
    let _a = p("fixture.rs:80:8 flow_ok_arm_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

fn flow_ok_arm_closure_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:86:4 flow_ok_arm_closure_open");
    x
}

pub fn flow_ok_arm_closure() {
    let _a = p("fixture.rs:94:8 flow_ok_arm_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:97:18 closure");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let v: Result<i64, i64>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = flow_ok_arm_closure_open(v);
        sink(r);
    };
    ctx_cl();
}

fn flow_ok_arm_iface_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:114:4 flow_ok_arm_iface_open");
    x
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:129:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let v: Result<i64, i64>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = flow_ok_arm_iface_open(v);
        sink(r);
    }
}

pub fn flow_ok_arm_iface() {
    let _a = p("fixture.rs:145:8 flow_ok_arm_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

fn flow_ok_arm_field_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:152:4 flow_ok_arm_field_open");
    x
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_ok_arm_field() {
    let _a = p("fixture.rs:164:8 flow_ok_arm_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_field_open(v);
    sink(r);
}

fn flow_ok_arm_elem_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:183:4 flow_ok_arm_elem_open");
    x
}

pub fn flow_ok_arm_elem() {
    let _a = p("fixture.rs:191:8 flow_ok_arm_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_elem_open(v);
    sink(r);
}

fn flow_ok_arm_ref_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:209:4 flow_ok_arm_ref_open");
    x
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:217:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_ok_arm_ref() {
    let _a = p("fixture.rs:222:8 flow_ok_arm_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = flow_ok_arm_ref_open(v);
    sink(r);
}

fn ctrl_1_call_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:241:4 ctrl_1_call_open");
    x
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:249:8 ctx_call_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_call_open(v);
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:264:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

fn ctrl_1_generic_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:270:4 ctrl_1_generic_open");
    x
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:278:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:284:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_generic_open(v);
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:300:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:306:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

fn ctrl_1_closure_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:312:4 ctrl_1_closure_open");
    x
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:320:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:323:18 closure");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let v: Result<i64, i64>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = ctrl_1_closure_open(v);
        sink(r);
    };
    ctx_cl();
}

fn ctrl_1_iface_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:340:4 ctrl_1_iface_open");
    x
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:355:8 CtxImplC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let v: Result<i64, i64>;
        if d() {
            v = Ok(a);
        } else {
            v = Err(b);
        }
        let r = ctrl_1_iface_open(v);
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:371:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

fn ctrl_1_field_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:378:4 ctrl_1_field_open");
    x
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:390:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_field_open(v);
    sink(r);
}

fn ctrl_1_elem_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:409:4 ctrl_1_elem_open");
    x
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:417:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_elem_open(v);
    sink(r);
}

fn ctrl_1_ref_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:435:4 ctrl_1_ref_open");
    x
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:443:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:448:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let v: Result<i64, i64>;
    if d() {
        v = Ok(a);
    } else {
        v = Err(b);
    }
    let r = ctrl_1_ref_open(v);
    sink(r);
}
