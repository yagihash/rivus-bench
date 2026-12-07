use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

fn flow_ok_arm_call_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:12:4 flow_ok_arm_call_open");
    x
}

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:20:8 ctx_call_e");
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
    let _a = p("fixture.rs:35:8 flow_ok_arm_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

fn flow_ok_arm_generic_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:41:4 flow_ok_arm_generic_open");
    x
}

pub fn flow_ok_arm_generic() {
    let _a = p("fixture.rs:49:8 flow_ok_arm_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:55:8 ctx_gen_e");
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

fn flow_ok_arm_closure_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:71:4 flow_ok_arm_closure_open");
    x
}

pub fn flow_ok_arm_closure() {
    let _a = p("fixture.rs:79:8 flow_ok_arm_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:82:18 closure");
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
    let _a = p("fixture.rs:99:4 flow_ok_arm_iface_open");
    x
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:114:8 CtxImplE::run");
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
    let _a = p("fixture.rs:130:8 flow_ok_arm_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

fn flow_ok_arm_field_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:137:4 flow_ok_arm_field_open");
    x
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_ok_arm_field() {
    let _a = p("fixture.rs:149:8 flow_ok_arm_field");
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
    let _a = p("fixture.rs:168:4 flow_ok_arm_elem_open");
    x
}

pub fn flow_ok_arm_elem() {
    let _a = p("fixture.rs:176:8 flow_ok_arm_elem");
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
    let _a = p("fixture.rs:194:4 flow_ok_arm_ref_open");
    x
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:202:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_ok_arm_ref() {
    let _a = p("fixture.rs:207:8 flow_ok_arm_ref");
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
    let _a = p("fixture.rs:226:4 ctrl_1_call_open");
    x
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:234:8 ctx_call_c");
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
    let _a = p("fixture.rs:249:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

fn ctrl_1_generic_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:255:4 ctrl_1_generic_open");
    x
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:263:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:269:8 ctx_gen_c");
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

fn ctrl_1_closure_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:285:4 ctrl_1_closure_open");
    x
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:293:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:296:18 closure");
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
    let _a = p("fixture.rs:313:4 ctrl_1_iface_open");
    x
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:328:8 CtxImplC::run");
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
    let _a = p("fixture.rs:344:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

fn ctrl_1_field_open(
    (Ok(x)
    | Err(x)): Result<i64, i64>,
) -> i64 {
    let _a = p("fixture.rs:351:4 ctrl_1_field_open");
    x
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:363:8 ctrl_1_field");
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
    let _a = p("fixture.rs:382:4 ctrl_1_elem_open");
    x
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:390:8 ctrl_1_elem");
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
    let _a = p("fixture.rs:408:4 ctrl_1_ref_open");
    x
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:416:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:421:8 ctrl_1_ref");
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
