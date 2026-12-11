use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_call_id")]
extern "C"
fn flow_arg_call_id(x: i64) -> i64 {
    let _a = p("fixture.rs:18:4 flow_arg_call_id");
    x
}

mod flow_arg_call_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_call_id(x: i64) -> i64;
    }
}

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:30:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_call_ffi::flow_arg_call_id(a) };
    r
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:38:8 flow_arg_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_generic_id")]
extern "C"
fn flow_arg_generic_id(x: i64) -> i64 {
    let _a = p("fixture.rs:48:4 flow_arg_generic_id");
    x
}

mod flow_arg_generic_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_generic_id(x: i64) -> i64;
    }
}

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:60:8 flow_arg_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:67:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_generic_ffi::flow_arg_generic_id(a) };
    r
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:76:8 flow_arg_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:83:8 flow_arg_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_closure_id")]
extern "C"
fn flow_arg_closure_id(x: i64) -> i64 {
    let _a = p("fixture.rs:93:4 flow_arg_closure_id");
    x
}

mod flow_arg_closure_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_closure_id(x: i64) -> i64;
    }
}

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:105:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:108:18 closure");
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
    let _a = p("fixture.rs:122:4 flow_arg_iface_id");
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
        let _a = p("fixture.rs:141:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_iface_ffi::flow_arg_iface_id(a) };
        r
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:150:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_field_id")]
extern "C"
fn flow_arg_field_id(x: i64) -> i64 {
    let _a = p("fixture.rs:161:4 flow_arg_field_id");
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
        let _a = p("fixture.rs:178:8 CtxBoxE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_field_ffi::flow_arg_field_id(a) };
        self.f = r;
    }
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:187:8 flow_arg_field");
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
    let _a = p("fixture.rs:199:4 flow_arg_elem_id");
    x
}

mod flow_arg_elem_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_elem_id(x: i64) -> i64;
    }
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:211:8 ctx_elem_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_elem_ffi::flow_arg_elem_id(a) };
    [r]
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:219:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_ref_id")]
extern "C"
fn flow_arg_ref_id(x: i64) -> i64 {
    let _a = p("fixture.rs:230:4 flow_arg_ref_id");
    x
}

mod flow_arg_ref_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_ref_id(x: i64) -> i64;
    }
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:242:8 ctx_out_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_ref_ffi::flow_arg_ref_id(a) };
    *ctx_o = r;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:250:8 flow_arg_ref");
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
    let _a = p("fixture.rs:262:4 ctrl_1_call_id");
    x
}

mod ctrl_1_call_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_call_id(x: i64) -> i64;
    }
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:274:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_call_ffi::ctrl_1_call_id(a) };
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:282:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_generic_id")]
extern "C"
fn ctrl_1_generic_id(x: i64) -> i64 {
    let _a = p("fixture.rs:292:4 ctrl_1_generic_id");
    x
}

mod ctrl_1_generic_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_generic_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:304:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:311:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_generic_ffi::ctrl_1_generic_id(a) };
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:320:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:327:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_closure_id")]
extern "C"
fn ctrl_1_closure_id(x: i64) -> i64 {
    let _a = p("fixture.rs:337:4 ctrl_1_closure_id");
    x
}

mod ctrl_1_closure_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_closure_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:349:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:352:18 closure");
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
    let _a = p("fixture.rs:366:4 ctrl_1_iface_id");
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
        let _a = p("fixture.rs:385:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_iface_ffi::ctrl_1_iface_id(a) };
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:394:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_field_id")]
extern "C"
fn ctrl_1_field_id(x: i64) -> i64 {
    let _a = p("fixture.rs:405:4 ctrl_1_field_id");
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
        let _a = p("fixture.rs:422:8 CtxBoxC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_field_ffi::ctrl_1_field_id(a) };
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:431:8 ctrl_1_field");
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
    let _a = p("fixture.rs:443:4 ctrl_1_elem_id");
    x
}

mod ctrl_1_elem_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_elem_id(x: i64) -> i64;
    }
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:455:8 ctx_elem_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_elem_ffi::ctrl_1_elem_id(a) };
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:463:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_ref_id")]
extern "C"
fn ctrl_1_ref_id(x: i64) -> i64 {
    let _a = p("fixture.rs:474:4 ctrl_1_ref_id");
    x
}

mod ctrl_1_ref_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_ref_id(x: i64) -> i64;
    }
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:486:8 ctx_out_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_ref_ffi::ctrl_1_ref_id(a) };
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:494:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_bound_id")]
extern "C"
fn flow_arg_bound_id(x: i64) -> i64 {
    let _a = p("fixture.rs:506:4 flow_arg_bound_id");
    x
}

mod flow_arg_bound_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_bound_id(x: i64) -> i64;
    }
}

pub fn flow_arg_bound() {
    let _a = p("fixture.rs:518:8 flow_arg_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:525:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:537:8 CtxBoundImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_bound_ffi::flow_arg_bound_id(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_impl_arg_id")]
extern "C"
fn flow_arg_impl_arg_id(x: i64) -> i64 {
    let _a = p("fixture.rs:549:4 flow_arg_impl_arg_id");
    x
}

mod flow_arg_impl_arg_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_impl_arg_id(x: i64) -> i64;
    }
}

pub fn flow_arg_impl_arg() {
    let _a = p("fixture.rs:561:8 flow_arg_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:568:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:580:8 CtxImplArgImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_impl_arg_ffi::flow_arg_impl_arg_id(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_impl_ret_id")]
extern "C"
fn flow_arg_impl_ret_id(x: i64) -> i64 {
    let _a = p("fixture.rs:592:4 flow_arg_impl_ret_id");
    x
}

mod flow_arg_impl_ret_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_impl_ret_id(x: i64) -> i64;
    }
}

pub fn flow_arg_impl_ret() {
    let _a = p("fixture.rs:604:8 flow_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:612:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:624:8 CtxMakeImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_impl_ret_ffi::flow_arg_impl_ret_id(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_bound_dyn_id")]
extern "C"
fn flow_arg_bound_dyn_id(x: i64) -> i64 {
    let _a = p("fixture.rs:636:4 flow_arg_bound_dyn_id");
    x
}

mod flow_arg_bound_dyn_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_bound_dyn_id(x: i64) -> i64;
    }
}

pub fn flow_arg_bound_dyn() {
    let _a = p("fixture.rs:648:8 flow_arg_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:655:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:667:8 CtxDynImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_bound_dyn_ffi::flow_arg_bound_dyn_id(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_bound_id")]
extern "C"
fn ctrl_1_bound_id(x: i64) -> i64 {
    let _a = p("fixture.rs:679:4 ctrl_1_bound_id");
    x
}

mod ctrl_1_bound_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_bound_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:691:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:698:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:710:8 CtxBoundImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_bound_ffi::ctrl_1_bound_id(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_impl_arg_id")]
extern "C"
fn ctrl_1_impl_arg_id(x: i64) -> i64 {
    let _a = p("fixture.rs:722:4 ctrl_1_impl_arg_id");
    x
}

mod ctrl_1_impl_arg_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_impl_arg_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:734:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:741:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:753:8 CtxImplArgImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_impl_arg_ffi::ctrl_1_impl_arg_id(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_impl_ret_id")]
extern "C"
fn ctrl_1_impl_ret_id(x: i64) -> i64 {
    let _a = p("fixture.rs:765:4 ctrl_1_impl_ret_id");
    x
}

mod ctrl_1_impl_ret_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_impl_ret_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:777:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:785:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:797:8 CtxMakeImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_impl_ret_ffi::ctrl_1_impl_ret_id(a) };
        r
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_bound_dyn_id")]
extern "C"
fn ctrl_1_bound_dyn_id(x: i64) -> i64 {
    let _a = p("fixture.rs:809:4 ctrl_1_bound_dyn_id");
    x
}

mod ctrl_1_bound_dyn_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_bound_dyn_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:821:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:828:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:840:8 CtxDynImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_bound_dyn_ffi::ctrl_1_bound_dyn_id(a) };
        r
    }
}
