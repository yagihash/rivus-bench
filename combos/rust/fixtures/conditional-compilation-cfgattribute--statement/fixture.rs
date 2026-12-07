use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    #[cfg(any())]
    let v: i64 = 10;
    #[cfg(all())]
    let v: i64 = ctx_src;
    sink(v);
}

pub fn flow_kept_statement_call() {
    let _a = p("fixture.rs:21:8 flow_kept_statement_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_kept_statement_generic() {
    let _a = p("fixture.rs:27:8 flow_kept_statement_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:33:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    #[cfg(any())]
    let v: i64 = 10;
    #[cfg(all())]
    let v: i64 = ctx_src;
    sink(v);
}

pub fn flow_kept_statement_closure() {
    let _a = p("fixture.rs:43:8 flow_kept_statement_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:46:18 closure");
        #[cfg(any())]
        let v: i64 = 10;
        #[cfg(all())]
        let v: i64 = ctx_src;
        sink(v);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:64:8 CtxImplE::run");
        #[cfg(any())]
        let v: i64 = 10;
        #[cfg(all())]
        let v: i64 = ctx_src;
        sink(v);
    }
}

pub fn flow_kept_statement_iface() {
    let _a = p("fixture.rs:74:8 flow_kept_statement_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_kept_statement_field() {
    let _a = p("fixture.rs:85:8 flow_kept_statement_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    #[cfg(any())]
    let v: i64 = 10;
    #[cfg(all())]
    let v: i64 = ctx_src;
    sink(v);
}

pub fn flow_kept_statement_elem() {
    let _a = p("fixture.rs:98:8 flow_kept_statement_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    #[cfg(any())]
    let v: i64 = 10;
    #[cfg(all())]
    let v: i64 = ctx_src;
    sink(v);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:110:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_kept_statement_ref() {
    let _a = p("fixture.rs:115:8 flow_kept_statement_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    #[cfg(any())]
    let v: i64 = 10;
    #[cfg(all())]
    let v: i64 = ctx_src;
    sink(v);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:128:8 ctx_call_c");
    #[cfg(any())]
    let v: i64 = ctx_src;
    #[cfg(all())]
    let v: i64 = 20;
    sink(v);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:137:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:143:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:149:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    #[cfg(any())]
    let v: i64 = ctx_src;
    #[cfg(all())]
    let v: i64 = 20;
    sink(v);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:159:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:162:18 closure");
        #[cfg(any())]
        let v: i64 = ctx_src;
        #[cfg(all())]
        let v: i64 = 20;
        sink(v);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:180:8 CtxImplC::run");
        #[cfg(any())]
        let v: i64 = ctx_src;
        #[cfg(all())]
        let v: i64 = 20;
        sink(v);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:190:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:201:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    #[cfg(any())]
    let v: i64 = ctx_src;
    #[cfg(all())]
    let v: i64 = 20;
    sink(v);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:214:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    #[cfg(any())]
    let v: i64 = ctx_src;
    #[cfg(all())]
    let v: i64 = 20;
    sink(v);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:226:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:231:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    #[cfg(any())]
    let v: i64 = ctx_src;
    #[cfg(all())]
    let v: i64 = 20;
    sink(v);
}
