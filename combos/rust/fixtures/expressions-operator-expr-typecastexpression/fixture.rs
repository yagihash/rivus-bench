use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn flow_operand_call() {
    let _a = p("fixture.rs:20:8 flow_operand_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_operand_generic() {
    let _a = p("fixture.rs:26:8 flow_operand_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:32:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn flow_operand_closure() {
    let _a = p("fixture.rs:41:8 flow_operand_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:44:18 closure");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:61:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn flow_operand_iface() {
    let _a = p("fixture.rs:70:8 flow_operand_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_operand_field() {
    let _a = p("fixture.rs:81:8 flow_operand_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn flow_operand_elem() {
    let _a = p("fixture.rs:93:8 flow_operand_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:104:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_operand_ref() {
    let _a = p("fixture.rs:109:8 flow_operand_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:121:8 ctx_call_c");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:129:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:135:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:141:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:150:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:153:18 closure");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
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
        let _a = p("fixture.rs:170:8 CtxImplC::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:179:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:190:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:202:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:213:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:218:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
}
