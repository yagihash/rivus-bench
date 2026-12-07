use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_i");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn flow_pattern_arm_call() {
    let _a = p("fixture.rs:26:8 flow_pattern_arm_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_pattern_arm_generic() {
    let _a = p("fixture.rs:32:8 flow_pattern_arm_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:38:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn flow_pattern_arm_closure() {
    let _a = p("fixture.rs:53:8 flow_pattern_arm_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:56:18 closure");
        macro_rules! low {
            ($skip:expr) => { 0..=2 };
        }
        let n = ctx_src & 3;
        let y: i64 = 20;
        let r = match n {
            low!(y) => 0,
            _ => -5,
        };
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:79:8 CtxImplI::run");
        macro_rules! low {
            ($skip:expr) => { 0..=2 };
        }
        let n = ctx_src & 3;
        let y: i64 = 20;
        let r = match n {
            low!(y) => 0,
            _ => -5,
        };
        sink(r);
    }
}

pub fn flow_pattern_arm_iface() {
    let _a = p("fixture.rs:94:8 flow_pattern_arm_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_pattern_arm_field() {
    let _a = p("fixture.rs:105:8 flow_pattern_arm_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn flow_pattern_arm_elem() {
    let _a = p("fixture.rs:123:8 flow_pattern_arm_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:140:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_pattern_arm_ref() {
    let _a = p("fixture.rs:145:8 flow_pattern_arm_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = ctx_src & 3;
    let y: i64 = 20;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:163:8 ctx_call_c");
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:177:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:183:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:189:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:204:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:207:18 closure");
        macro_rules! low {
            ($skip:expr) => { 0..=2 };
        }
        let n = 10 & 3;
        let y: i64 = ctx_src;
        let r = match n {
            low!(y) => 0,
            _ => -5,
        };
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:230:8 CtxImplC::run");
        macro_rules! low {
            ($skip:expr) => { 0..=2 };
        }
        let n = 10 & 3;
        let y: i64 = ctx_src;
        let r = match n {
            low!(y) => 0,
            _ => -5,
        };
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:245:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:256:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:274:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:291:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:296:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    macro_rules! low {
        ($skip:expr) => { 0..=2 };
    }
    let n = 10 & 3;
    let y: i64 = ctx_src;
    let r = match n {
        low!(y) => 0,
        _ => -5,
    };
    sink(r);
}
