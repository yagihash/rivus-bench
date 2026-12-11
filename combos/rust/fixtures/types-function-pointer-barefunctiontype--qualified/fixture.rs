use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_call_ext(x: i64) -> i64 { x }

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:18:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_call_ext;
    let r = unsafe { f(a) };
    sink(r);
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:28:8 flow_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_generic_ext(x: i64) -> i64 { x }

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:37:8 flow_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:43:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_generic_ext;
    let r = unsafe { f(a) };
    sink(r);
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:54:8 flow_arg_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:60:8 flow_arg_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_closure_ext(x: i64) -> i64 { x }

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:69:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:72:18 closure");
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
        let _a = p("fixture.rs:94:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_iface_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:105:8 flow_arg_iface");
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
    let _a = p("fixture.rs:119:8 flow_arg_field");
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
    let _a = p("fixture.rs:136:8 flow_arg_elem");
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
    let _a = p("fixture.rs:152:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:157:8 flow_arg_ref");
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
    let _a = p("fixture.rs:174:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_call_ext;
    let r = unsafe { f(a) };
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:184:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_generic_ext(x: i64) -> i64 { x }

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:193:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:199:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_generic_ext;
    let r = unsafe { f(a) };
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:210:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:216:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_closure_ext(x: i64) -> i64 { x }

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:225:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:228:18 closure");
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
        let _a = p("fixture.rs:250:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_iface_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:261:8 ctrl_1_iface");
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
    let _a = p("fixture.rs:275:8 ctrl_1_field");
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
    let _a = p("fixture.rs:292:8 ctrl_1_elem");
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
    let _a = p("fixture.rs:308:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:313:8 ctrl_1_ref");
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

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_call_ext(x: String) -> String { x }

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:330:8 ctx_call_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = flow_arg_string_call_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

pub fn flow_arg_string_call() {
    let _a = p("fixture.rs:340:8 flow_arg_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_generic_ext(x: String) -> String { x }

pub fn flow_arg_string_generic() {
    let _a = p("fixture.rs:349:8 flow_arg_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:355:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = flow_arg_string_generic_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

pub fn flow_arg_string_file() {
    let _a = p("fixture.rs:366:8 flow_arg_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_arg_string_pkg() {
    let _a = p("fixture.rs:372:8 flow_arg_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_closure_ext(x: String) -> String { x }

pub fn flow_arg_string_closure() {
    let _a = p("fixture.rs:381:8 flow_arg_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:384:18 closure");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = flow_arg_string_closure_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    };
    ctx_cl();
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_iface_ext(x: String) -> String { x }

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:406:8 CtxImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = flow_arg_string_iface_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    }
}

pub fn flow_arg_string_iface() {
    let _a = p("fixture.rs:417:8 flow_arg_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_field_ext(x: String) -> String { x }

struct CtxBoxSE {
    f: String,
}

pub fn flow_arg_string_field() {
    let _a = p("fixture.rs:431:8 flow_arg_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = flow_arg_string_field_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_elem_ext(x: String) -> String { x }

pub fn flow_arg_string_elem() {
    let _a = p("fixture.rs:448:8 flow_arg_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = flow_arg_string_elem_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_ref_ext(x: String) -> String { x }

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:464:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_arg_string_ref() {
    let _a = p("fixture.rs:469:8 flow_arg_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = flow_arg_string_ref_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_call_ext(x: String) -> String { x }

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:486:8 ctx_call_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = ctrl_2_call_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:496:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_generic_ext(x: String) -> String { x }

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:505:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:511:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = ctrl_2_generic_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:522:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:528:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_closure_ext(x: String) -> String { x }

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:537:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:540:18 closure");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = ctrl_2_closure_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    };
    ctx_cl();
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_iface_ext(x: String) -> String { x }

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:562:8 CtxImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = ctrl_2_iface_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:573:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_field_ext(x: String) -> String { x }

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:587:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = ctrl_2_field_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_elem_ext(x: String) -> String { x }

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:604:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = ctrl_2_elem_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_ref_ext(x: String) -> String { x }

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:620:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:625:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    #[allow(improper_ctypes_definitions)]
    let f: unsafe extern "C" fn(String) -> String = ctrl_2_ref_ext;
    let r = unsafe { f(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_bound_ext(x: i64) -> i64 { x }

pub fn flow_arg_bound() {
    let _a = p("fixture.rs:642:8 flow_arg_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:648:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:660:8 CtxBoundImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_bound_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_impl_arg_ext(x: i64) -> i64 { x }

pub fn flow_arg_impl_arg() {
    let _a = p("fixture.rs:674:8 flow_arg_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:680:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:692:8 CtxImplArgImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_impl_arg_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_impl_ret_ext(x: i64) -> i64 { x }

pub fn flow_arg_impl_ret() {
    let _a = p("fixture.rs:706:8 flow_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:713:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:725:8 CtxMakeImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_impl_ret_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_bound_dyn_ext(x: i64) -> i64 { x }

pub fn flow_arg_bound_dyn() {
    let _a = p("fixture.rs:739:8 flow_arg_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:745:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:757:8 CtxDynImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = flow_arg_bound_dyn_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_bound_ext(x: i64) -> i64 { x }

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:771:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:777:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:789:8 CtxBoundImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_bound_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_impl_arg_ext(x: i64) -> i64 { x }

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:803:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:809:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:821:8 CtxImplArgImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_impl_arg_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_impl_ret_ext(x: i64) -> i64 { x }

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:835:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:842:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:854:8 CtxMakeImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_impl_ret_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_1_bound_dyn_ext(x: i64) -> i64 { x }

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:868:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:874:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:886:8 CtxDynImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(i64) -> i64 = ctrl_1_bound_dyn_ext;
        let r = unsafe { f(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_bound_ext(x: String) -> String { x }

pub fn flow_arg_string_bound() {
    let _a = p("fixture.rs:900:8 flow_arg_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:906:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:918:8 CtxBoundImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = flow_arg_string_bound_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_impl_arg_ext(x: String) -> String { x }

pub fn flow_arg_string_impl_arg() {
    let _a = p("fixture.rs:932:8 flow_arg_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:938:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:950:8 CtxImplArgImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = flow_arg_string_impl_arg_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_impl_ret_ext(x: String) -> String { x }

pub fn flow_arg_string_impl_ret() {
    let _a = p("fixture.rs:964:8 flow_arg_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:971:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:983:8 CtxMakeImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = flow_arg_string_impl_ret_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn flow_arg_string_bound_dyn_ext(x: String) -> String { x }

pub fn flow_arg_string_bound_dyn() {
    let _a = p("fixture.rs:997:8 flow_arg_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1003:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1015:8 CtxDynImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = flow_arg_string_bound_dyn_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_bound_ext(x: String) -> String { x }

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1029:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1035:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1047:8 CtxBoundImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = ctrl_2_bound_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_impl_arg_ext(x: String) -> String { x }

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1061:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1067:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1079:8 CtxImplArgImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = ctrl_2_impl_arg_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_impl_ret_ext(x: String) -> String { x }

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1093:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1100:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1112:8 CtxMakeImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = ctrl_2_impl_ret_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
extern "C" fn ctrl_2_bound_dyn_ext(x: String) -> String { x }

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1126:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1132:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1144:8 CtxDynImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        #[allow(improper_ctypes_definitions)]
        let f: unsafe extern "C" fn(String) -> String = ctrl_2_bound_dyn_ext;
        let r = unsafe { f(a) };
        sink_string(r);
    }
}
