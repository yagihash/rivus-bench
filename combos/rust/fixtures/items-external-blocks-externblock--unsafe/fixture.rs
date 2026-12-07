use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_call_id")]
extern "C"
fn flow_arg_call_id(x: i64) -> i64 {
    let _a = p("fixture.rs:15:4 flow_arg_call_id");
    x
}

mod flow_arg_call_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_call_id(x: i64) -> i64;
    }
}

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:27:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_call_ffi::flow_arg_call_id(a) };
    sink(r);
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:35:8 flow_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_generic_id")]
extern "C"
fn flow_arg_generic_id(x: i64) -> i64 {
    let _a = p("fixture.rs:44:4 flow_arg_generic_id");
    x
}

mod flow_arg_generic_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_generic_id(x: i64) -> i64;
    }
}

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:56:8 flow_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:62:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_generic_ffi::flow_arg_generic_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_closure_id")]
extern "C"
fn flow_arg_closure_id(x: i64) -> i64 {
    let _a = p("fixture.rs:74:4 flow_arg_closure_id");
    x
}

mod flow_arg_closure_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_closure_id(x: i64) -> i64;
    }
}

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:86:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:89:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_closure_ffi::flow_arg_closure_id(a) };
        sink(r);
    };
    ctx_cl();
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_iface_id")]
extern "C"
fn flow_arg_iface_id(x: i64) -> i64 {
    let _a = p("fixture.rs:102:4 flow_arg_iface_id");
    x
}

mod flow_arg_iface_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_iface_id(x: i64) -> i64;
    }
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:121:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_iface_ffi::flow_arg_iface_id(a) };
        sink(r);
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:130:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_field_id")]
extern "C"
fn flow_arg_field_id(x: i64) -> i64 {
    let _a = p("fixture.rs:140:4 flow_arg_field_id");
    x
}

mod flow_arg_field_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_field_id(x: i64) -> i64;
    }
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:156:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_field_ffi::flow_arg_field_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_elem_id")]
extern "C"
fn flow_arg_elem_id(x: i64) -> i64 {
    let _a = p("fixture.rs:171:4 flow_arg_elem_id");
    x
}

mod flow_arg_elem_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_elem_id(x: i64) -> i64;
    }
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:183:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_elem_ffi::flow_arg_elem_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_ref_id")]
extern "C"
fn flow_arg_ref_id(x: i64) -> i64 {
    let _a = p("fixture.rs:197:4 flow_arg_ref_id");
    x
}

mod flow_arg_ref_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_ref_id(x: i64) -> i64;
    }
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:209:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:214:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_ref_ffi::flow_arg_ref_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_call_id")]
extern "C"
fn ctrl_1_call_id(x: i64) -> i64 {
    let _a = p("fixture.rs:229:4 ctrl_1_call_id");
    x
}

mod ctrl_1_call_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_call_id(x: i64) -> i64;
    }
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:241:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_call_ffi::ctrl_1_call_id(a) };
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:249:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_generic_id")]
extern "C"
fn ctrl_1_generic_id(x: i64) -> i64 {
    let _a = p("fixture.rs:258:4 ctrl_1_generic_id");
    x
}

mod ctrl_1_generic_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_generic_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:270:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:276:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_generic_ffi::ctrl_1_generic_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_closure_id")]
extern "C"
fn ctrl_1_closure_id(x: i64) -> i64 {
    let _a = p("fixture.rs:288:4 ctrl_1_closure_id");
    x
}

mod ctrl_1_closure_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_closure_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:300:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:303:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_closure_ffi::ctrl_1_closure_id(a) };
        sink(r);
    };
    ctx_cl();
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_iface_id")]
extern "C"
fn ctrl_1_iface_id(x: i64) -> i64 {
    let _a = p("fixture.rs:316:4 ctrl_1_iface_id");
    x
}

mod ctrl_1_iface_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_iface_id(x: i64) -> i64;
    }
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:335:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_iface_ffi::ctrl_1_iface_id(a) };
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:344:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_field_id")]
extern "C"
fn ctrl_1_field_id(x: i64) -> i64 {
    let _a = p("fixture.rs:354:4 ctrl_1_field_id");
    x
}

mod ctrl_1_field_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_field_id(x: i64) -> i64;
    }
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:370:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_field_ffi::ctrl_1_field_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_elem_id")]
extern "C"
fn ctrl_1_elem_id(x: i64) -> i64 {
    let _a = p("fixture.rs:385:4 ctrl_1_elem_id");
    x
}

mod ctrl_1_elem_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_elem_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:397:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_elem_ffi::ctrl_1_elem_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_ref_id")]
extern "C"
fn ctrl_1_ref_id(x: i64) -> i64 {
    let _a = p("fixture.rs:411:4 ctrl_1_ref_id");
    x
}

mod ctrl_1_ref_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_ref_id(x: i64) -> i64;
    }
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:423:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:428:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_ref_ffi::ctrl_1_ref_id(a) };
    sink(r);
}
