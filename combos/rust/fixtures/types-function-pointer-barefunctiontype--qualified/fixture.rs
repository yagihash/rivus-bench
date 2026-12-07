use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_call_ext(x: i64) -> i64 { x }

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_call_ext;
    let r = unsafe { f(a) };
    sink(r);
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:25:8 flow_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_generic_ext(x: i64) -> i64 { x }

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:34:8 flow_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:40:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_generic_ext;
    let r = unsafe { f(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_closure_ext(x: i64) -> i64 { x }

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:54:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:57:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_closure_ext;
        let r = unsafe { f(a) };
        sink(r);
    };
    ctx_cl();
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_iface_ext(x: i64) -> i64 { x }

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:79:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_iface_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:90:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_field_ext(x: i64) -> i64 { x }

struct CtxBoxE {
    f: i64,
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:104:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_field_ext;
    let r = unsafe { f(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_elem_ext(x: i64) -> i64 { x }

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:121:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_elem_ext;
    let r = unsafe { f(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_ref_ext(x: i64) -> i64 { x }

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:137:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:142:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_ref_ext;
    let r = unsafe { f(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_call_ext(x: i64) -> i64 { x }

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:159:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_call_ext;
    let r = unsafe { f(a) };
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:169:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_generic_ext(x: i64) -> i64 { x }

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:178:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:184:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_generic_ext;
    let r = unsafe { f(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_closure_ext(x: i64) -> i64 { x }

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:198:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:201:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_closure_ext;
        let r = unsafe { f(a) };
        sink(r);
    };
    ctx_cl();
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_iface_ext(x: i64) -> i64 { x }

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:223:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_iface_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:234:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_field_ext(x: i64) -> i64 { x }

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:248:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_field_ext;
    let r = unsafe { f(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_elem_ext(x: i64) -> i64 { x }

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:265:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_elem_ext;
    let r = unsafe { f(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_ref_ext(x: i64) -> i64 { x }

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:281:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:286:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_ref_ext;
    let r = unsafe { f(a) };
    sink(r);
}
