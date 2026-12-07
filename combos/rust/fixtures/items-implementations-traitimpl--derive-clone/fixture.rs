use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let b = a.clone();
    sink(b.v);
}

pub fn flow_clone_call() {
    let _a = p("fixture.rs:22:8 flow_clone_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_clone_generic() {
    let _a = p("fixture.rs:28:8 flow_clone_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:34:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let b = a.clone();
    sink(b.v);
}

pub fn flow_clone_closure() {
    let _a = p("fixture.rs:45:8 flow_clone_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:48:18 closure");
        #[derive(Clone)]
        struct FlP<T> { v: T }
        let a = FlP { v: ctx_src };
        let u: i64 = 20;
        let b = a.clone();
        sink(b.v);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:67:8 CtxImplE::run");
        #[derive(Clone)]
        struct FlP<T> { v: T }
        let a = FlP { v: ctx_src };
        let u: i64 = 20;
        let b = a.clone();
        sink(b.v);
    }
}

pub fn flow_clone_iface() {
    let _a = p("fixture.rs:78:8 flow_clone_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_clone_field() {
    let _a = p("fixture.rs:89:8 flow_clone_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let b = a.clone();
    sink(b.v);
}

pub fn flow_clone_elem() {
    let _a = p("fixture.rs:103:8 flow_clone_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let b = a.clone();
    sink(b.v);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:116:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_clone_ref() {
    let _a = p("fixture.rs:121:8 flow_clone_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let b = a.clone();
    sink(b.v);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:135:8 ctx_call_c");
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let b = a.clone();
    sink(b.v);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:145:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:151:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:157:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let b = a.clone();
    sink(b.v);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:168:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:171:18 closure");
        #[derive(Clone)]
        struct FlP<T> { v: T }
        let a = FlP { v: 10 };
        let u: i64 = ctx_src;
        let b = a.clone();
        sink(b.v);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:190:8 CtxImplC::run");
        #[derive(Clone)]
        struct FlP<T> { v: T }
        let a = FlP { v: 10 };
        let u: i64 = ctx_src;
        let b = a.clone();
        sink(b.v);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:201:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:212:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let b = a.clone();
    sink(b.v);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:226:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let b = a.clone();
    sink(b.v);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:239:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:244:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    #[derive(Clone)]
    struct FlP<T> { v: T }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let b = a.clone();
    sink(b.v);
}
