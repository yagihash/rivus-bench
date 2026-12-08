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

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:27:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_call_ffi::flow_arg_call_id(a) };
    r
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:35:8 flow_arg_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_generic_id")]
extern "C"
fn flow_arg_generic_id(x: i64) -> i64 {
    let _a = p("fixture.rs:45:4 flow_arg_generic_id");
    x
}

mod flow_arg_generic_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_generic_id(x: i64) -> i64;
    }
}

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:57:8 flow_arg_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:64:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_generic_ffi::flow_arg_generic_id(a) };
    r
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_closure_id")]
extern "C"
fn flow_arg_closure_id(x: i64) -> i64 {
    let _a = p("fixture.rs:76:4 flow_arg_closure_id");
    x
}

mod flow_arg_closure_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_closure_id(x: i64) -> i64;
    }
}

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:88:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:91:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_closure_ffi::flow_arg_closure_id(a) };
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_iface_id")]
extern "C"
fn flow_arg_iface_id(x: i64) -> i64 {
    let _a = p("fixture.rs:105:4 flow_arg_iface_id");
    x
}

mod flow_arg_iface_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_iface_id(x: i64) -> i64;
    }
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:124:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_iface_ffi::flow_arg_iface_id(a) };
        r
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:133:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_field_id")]
extern "C"
fn flow_arg_field_id(x: i64) -> i64 {
    let _a = p("fixture.rs:144:4 flow_arg_field_id");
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

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:161:8 CtxBoxE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_field_ffi::flow_arg_field_id(a) };
        self.f = r;
    }
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:170:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_elem_id")]
extern "C"
fn flow_arg_elem_id(x: i64) -> i64 {
    let _a = p("fixture.rs:182:4 flow_arg_elem_id");
    x
}

mod flow_arg_elem_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_elem_id(x: i64) -> i64;
    }
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:194:8 ctx_elem_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_elem_ffi::flow_arg_elem_id(a) };
    [r]
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:202:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_ref_id")]
extern "C"
fn flow_arg_ref_id(x: i64) -> i64 {
    let _a = p("fixture.rs:213:4 flow_arg_ref_id");
    x
}

mod flow_arg_ref_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_ref_id(x: i64) -> i64;
    }
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:225:8 ctx_out_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_ref_ffi::flow_arg_ref_id(a) };
    *ctx_o = r;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:233:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_call_id")]
extern "C"
fn ctrl_1_call_id(x: i64) -> i64 {
    let _a = p("fixture.rs:245:4 ctrl_1_call_id");
    x
}

mod ctrl_1_call_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_call_id(x: i64) -> i64;
    }
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:257:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_call_ffi::ctrl_1_call_id(a) };
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:265:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_generic_id")]
extern "C"
fn ctrl_1_generic_id(x: i64) -> i64 {
    let _a = p("fixture.rs:275:4 ctrl_1_generic_id");
    x
}

mod ctrl_1_generic_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_generic_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:287:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:294:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_generic_ffi::ctrl_1_generic_id(a) };
    r
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_closure_id")]
extern "C"
fn ctrl_1_closure_id(x: i64) -> i64 {
    let _a = p("fixture.rs:306:4 ctrl_1_closure_id");
    x
}

mod ctrl_1_closure_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_closure_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:318:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:321:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_closure_ffi::ctrl_1_closure_id(a) };
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_iface_id")]
extern "C"
fn ctrl_1_iface_id(x: i64) -> i64 {
    let _a = p("fixture.rs:335:4 ctrl_1_iface_id");
    x
}

mod ctrl_1_iface_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_iface_id(x: i64) -> i64;
    }
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:354:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_iface_ffi::ctrl_1_iface_id(a) };
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:363:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_field_id")]
extern "C"
fn ctrl_1_field_id(x: i64) -> i64 {
    let _a = p("fixture.rs:374:4 ctrl_1_field_id");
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

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:391:8 CtxBoxC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_field_ffi::ctrl_1_field_id(a) };
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:400:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_elem_id")]
extern "C"
fn ctrl_1_elem_id(x: i64) -> i64 {
    let _a = p("fixture.rs:412:4 ctrl_1_elem_id");
    x
}

mod ctrl_1_elem_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_elem_id(x: i64) -> i64;
    }
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:424:8 ctx_elem_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_elem_ffi::ctrl_1_elem_id(a) };
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:432:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_ref_id")]
extern "C"
fn ctrl_1_ref_id(x: i64) -> i64 {
    let _a = p("fixture.rs:443:4 ctrl_1_ref_id");
    x
}

mod ctrl_1_ref_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_ref_id(x: i64) -> i64;
    }
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:455:8 ctx_out_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_ref_ffi::ctrl_1_ref_id(a) };
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:463:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
