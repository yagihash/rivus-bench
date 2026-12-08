use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    r
}

pub fn flow_operand_call() {
    let _a = p("fixture.rs:20:8 flow_operand_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_operand_generic() {
    let _a = p("fixture.rs:27:8 flow_operand_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:34:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    r
}

pub fn flow_operand_closure() {
    let _a = p("fixture.rs:43:8 flow_operand_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:46:18 closure");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        r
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
        let _a = p("fixture.rs:64:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        r
    }
}

pub fn flow_operand_iface() {
    let _a = p("fixture.rs:73:8 flow_operand_iface");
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
        let _a = p("fixture.rs:86:8 CtxBoxE::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        self.f = r;
    }
}

pub fn flow_operand_field() {
    let _a = p("fixture.rs:95:8 flow_operand_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:104:8 ctx_elem_e");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    [r]
}

pub fn flow_operand_elem() {
    let _a = p("fixture.rs:112:8 flow_operand_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:120:8 ctx_out_e");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    *ctx_o = r;
}

pub fn flow_operand_ref() {
    let _a = p("fixture.rs:128:8 flow_operand_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:137:8 ctx_call_c");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:145:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:152:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:159:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    r
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:168:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:171:18 closure");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        r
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
        let _a = p("fixture.rs:189:8 CtxImplC::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:198:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:211:8 CtxBoxC::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:220:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:229:8 ctx_elem_c");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:237:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:245:8 ctx_out_c");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:253:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
