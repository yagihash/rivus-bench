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
unsafe extern "C" fn flow_arg_call_id(a: i64) -> i64 { a }

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:18:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_call_id(a) };
    sink(r);
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:26:8 flow_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_generic_id(a: i64) -> i64 { a }

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:35:8 flow_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:41:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_generic_id(a) };
    sink(r);
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:50:8 flow_arg_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:56:8 flow_arg_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_closure_id(a: i64) -> i64 { a }

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:65:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:68:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_closure_id(a) };
        sink(r);
    };
    ctx_cl();
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_iface_id(a: i64) -> i64 { a }

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:88:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_iface_id(a) };
        sink(r);
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:97:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_field_id(a: i64) -> i64 { a }

struct CtxBoxE {
    f: i64,
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:111:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_field_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_elem_id(a: i64) -> i64 { a }

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:126:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_elem_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_ref_id(a: i64) -> i64 { a }

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:140:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:145:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_ref_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_call_id(a: i64) -> i64 { a }

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:160:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_call_id(a) };
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:168:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_generic_id(a: i64) -> i64 { a }

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:177:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:183:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_generic_id(a) };
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:192:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:198:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_closure_id(a: i64) -> i64 { a }

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:207:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:210:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_closure_id(a) };
        sink(r);
    };
    ctx_cl();
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_iface_id(a: i64) -> i64 { a }

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:230:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_iface_id(a) };
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:239:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_field_id(a: i64) -> i64 { a }

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:253:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_field_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_elem_id(a: i64) -> i64 { a }

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:268:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_elem_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_ref_id(a: i64) -> i64 { a }

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:282:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:287:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_ref_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_call_id(a: String) -> String { a }

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:302:8 ctx_call_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_call_id(a) };
    sink_string(r);
}

pub fn flow_arg_string_call() {
    let _a = p("fixture.rs:310:8 flow_arg_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_generic_id(a: String) -> String { a }

pub fn flow_arg_string_generic() {
    let _a = p("fixture.rs:319:8 flow_arg_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:325:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_generic_id(a) };
    sink_string(r);
}

pub fn flow_arg_string_file() {
    let _a = p("fixture.rs:334:8 flow_arg_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_arg_string_pkg() {
    let _a = p("fixture.rs:340:8 flow_arg_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_closure_id(a: String) -> String { a }

pub fn flow_arg_string_closure() {
    let _a = p("fixture.rs:349:8 flow_arg_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:352:18 closure");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_closure_id(a) };
        sink_string(r);
    };
    ctx_cl();
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_iface_id(a: String) -> String { a }

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:372:8 CtxImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_iface_id(a) };
        sink_string(r);
    }
}

pub fn flow_arg_string_iface() {
    let _a = p("fixture.rs:381:8 flow_arg_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_field_id(a: String) -> String { a }

struct CtxBoxSE {
    f: String,
}

pub fn flow_arg_string_field() {
    let _a = p("fixture.rs:395:8 flow_arg_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_field_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_elem_id(a: String) -> String { a }

pub fn flow_arg_string_elem() {
    let _a = p("fixture.rs:410:8 flow_arg_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_elem_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_ref_id(a: String) -> String { a }

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:424:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_arg_string_ref() {
    let _a = p("fixture.rs:429:8 flow_arg_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_ref_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_call_id(a: String) -> String { a }

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:444:8 ctx_call_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_call_id(a) };
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:452:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_generic_id(a: String) -> String { a }

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:461:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:467:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_generic_id(a) };
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:476:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:482:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_closure_id(a: String) -> String { a }

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:491:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:494:18 closure");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_closure_id(a) };
        sink_string(r);
    };
    ctx_cl();
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_iface_id(a: String) -> String { a }

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:514:8 CtxImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_iface_id(a) };
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:523:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_field_id(a: String) -> String { a }

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:537:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_field_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_elem_id(a: String) -> String { a }

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:552:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_elem_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_ref_id(a: String) -> String { a }

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:566:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:571:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_ref_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_bound_id(a: i64) -> i64 { a }

pub fn flow_arg_bound() {
    let _a = p("fixture.rs:586:8 flow_arg_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:592:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:604:8 CtxBoundImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_bound_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_impl_arg_id(a: i64) -> i64 { a }

pub fn flow_arg_impl_arg() {
    let _a = p("fixture.rs:616:8 flow_arg_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:622:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:634:8 CtxImplArgImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_impl_arg_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_impl_ret_id(a: i64) -> i64 { a }

pub fn flow_arg_impl_ret() {
    let _a = p("fixture.rs:646:8 flow_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:653:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:665:8 CtxMakeImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_impl_ret_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_bound_dyn_id(a: i64) -> i64 { a }

pub fn flow_arg_bound_dyn() {
    let _a = p("fixture.rs:677:8 flow_arg_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:683:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:695:8 CtxDynImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_bound_dyn_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_bound_id(a: i64) -> i64 { a }

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:707:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:713:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:725:8 CtxBoundImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_bound_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_impl_arg_id(a: i64) -> i64 { a }

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:737:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:743:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:755:8 CtxImplArgImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_impl_arg_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_impl_ret_id(a: i64) -> i64 { a }

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:767:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:774:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:786:8 CtxMakeImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_impl_ret_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_1_bound_dyn_id(a: i64) -> i64 { a }

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:798:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:804:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:816:8 CtxDynImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_bound_dyn_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_bound_id(a: String) -> String { a }

pub fn flow_arg_string_bound() {
    let _a = p("fixture.rs:828:8 flow_arg_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:834:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:846:8 CtxBoundImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_bound_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_impl_arg_id(a: String) -> String { a }

pub fn flow_arg_string_impl_arg() {
    let _a = p("fixture.rs:858:8 flow_arg_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:864:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:876:8 CtxImplArgImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_impl_arg_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_impl_ret_id(a: String) -> String { a }

pub fn flow_arg_string_impl_ret() {
    let _a = p("fixture.rs:888:8 flow_arg_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:895:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:907:8 CtxMakeImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_impl_ret_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn flow_arg_string_bound_dyn_id(a: String) -> String { a }

pub fn flow_arg_string_bound_dyn() {
    let _a = p("fixture.rs:919:8 flow_arg_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:925:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:937:8 CtxDynImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_bound_dyn_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_bound_id(a: String) -> String { a }

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:949:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:955:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:967:8 CtxBoundImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_bound_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_impl_arg_id(a: String) -> String { a }

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:979:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:985:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:997:8 CtxImplArgImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_impl_arg_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_impl_ret_id(a: String) -> String { a }

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1009:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1016:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1028:8 CtxMakeImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_impl_ret_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
unsafe extern "C" fn ctrl_2_bound_dyn_id(a: String) -> String { a }

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1040:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1046:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1058:8 CtxDynImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_bound_dyn_id(a) };
        sink_string(r);
    }
}
