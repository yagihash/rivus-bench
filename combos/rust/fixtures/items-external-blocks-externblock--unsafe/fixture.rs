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

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:30:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_call_ffi::flow_arg_call_id(a) };
    sink(r);
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:38:8 flow_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_generic_id")]
extern "C"
fn flow_arg_generic_id(x: i64) -> i64 {
    let _a = p("fixture.rs:47:4 flow_arg_generic_id");
    x
}

mod flow_arg_generic_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_generic_id(x: i64) -> i64;
    }
}

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:59:8 flow_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:65:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let r = unsafe { flow_arg_generic_ffi::flow_arg_generic_id(a) };
    sink(r);
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:74:8 flow_arg_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:80:8 flow_arg_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_closure_id")]
extern "C"
fn flow_arg_closure_id(x: i64) -> i64 {
    let _a = p("fixture.rs:89:4 flow_arg_closure_id");
    x
}

mod flow_arg_closure_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_closure_id(x: i64) -> i64;
    }
}

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:101:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:104:18 closure");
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
    let _a = p("fixture.rs:117:4 flow_arg_iface_id");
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
        let _a = p("fixture.rs:136:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_iface_ffi::flow_arg_iface_id(a) };
        sink(r);
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:145:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_field_id")]
extern "C"
fn flow_arg_field_id(x: i64) -> i64 {
    let _a = p("fixture.rs:155:4 flow_arg_field_id");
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
    let _a = p("fixture.rs:171:8 flow_arg_field");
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
    let _a = p("fixture.rs:186:4 flow_arg_elem_id");
    x
}

mod flow_arg_elem_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_elem_id(x: i64) -> i64;
    }
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:198:8 flow_arg_elem");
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
    let _a = p("fixture.rs:212:4 flow_arg_ref_id");
    x
}

mod flow_arg_ref_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_ref_id(x: i64) -> i64;
    }
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:224:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:229:8 flow_arg_ref");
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
    let _a = p("fixture.rs:244:4 ctrl_1_call_id");
    x
}

mod ctrl_1_call_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_call_id(x: i64) -> i64;
    }
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:256:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_call_ffi::ctrl_1_call_id(a) };
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:264:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_generic_id")]
extern "C"
fn ctrl_1_generic_id(x: i64) -> i64 {
    let _a = p("fixture.rs:273:4 ctrl_1_generic_id");
    x
}

mod ctrl_1_generic_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_generic_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:285:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:291:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_generic_ffi::ctrl_1_generic_id(a) };
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:300:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:306:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_closure_id")]
extern "C"
fn ctrl_1_closure_id(x: i64) -> i64 {
    let _a = p("fixture.rs:315:4 ctrl_1_closure_id");
    x
}

mod ctrl_1_closure_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_closure_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:327:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:330:18 closure");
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
    let _a = p("fixture.rs:343:4 ctrl_1_iface_id");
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
        let _a = p("fixture.rs:362:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_iface_ffi::ctrl_1_iface_id(a) };
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:371:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_field_id")]
extern "C"
fn ctrl_1_field_id(x: i64) -> i64 {
    let _a = p("fixture.rs:381:4 ctrl_1_field_id");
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
    let _a = p("fixture.rs:397:8 ctrl_1_field");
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
    let _a = p("fixture.rs:412:4 ctrl_1_elem_id");
    x
}

mod ctrl_1_elem_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_elem_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:424:8 ctrl_1_elem");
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
    let _a = p("fixture.rs:438:4 ctrl_1_ref_id");
    x
}

mod ctrl_1_ref_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_ref_id(x: i64) -> i64;
    }
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:450:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:455:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let r = unsafe { ctrl_1_ref_ffi::ctrl_1_ref_id(a) };
    sink(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_call_id")]
extern "C"
fn flow_arg_string_call_id(x: String) -> String {
    let _a = p("fixture.rs:470:4 flow_arg_string_call_id");
    x
}

mod flow_arg_string_call_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_call_id(x: String) -> String;
    }
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:482:8 ctx_call_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_call_ffi::flow_arg_string_call_id(a) };
    sink_string(r);
}

pub fn flow_arg_string_call() {
    let _a = p("fixture.rs:490:8 flow_arg_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_generic_id")]
extern "C"
fn flow_arg_string_generic_id(x: String) -> String {
    let _a = p("fixture.rs:499:4 flow_arg_string_generic_id");
    x
}

mod flow_arg_string_generic_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_generic_id(x: String) -> String;
    }
}

pub fn flow_arg_string_generic() {
    let _a = p("fixture.rs:511:8 flow_arg_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:517:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_generic_ffi::flow_arg_string_generic_id(a) };
    sink_string(r);
}

pub fn flow_arg_string_file() {
    let _a = p("fixture.rs:526:8 flow_arg_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_arg_string_pkg() {
    let _a = p("fixture.rs:532:8 flow_arg_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_closure_id")]
extern "C"
fn flow_arg_string_closure_id(x: String) -> String {
    let _a = p("fixture.rs:541:4 flow_arg_string_closure_id");
    x
}

mod flow_arg_string_closure_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_closure_id(x: String) -> String;
    }
}

pub fn flow_arg_string_closure() {
    let _a = p("fixture.rs:553:8 flow_arg_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:556:18 closure");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_closure_ffi::flow_arg_string_closure_id(a) };
        sink_string(r);
    };
    ctx_cl();
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_iface_id")]
extern "C"
fn flow_arg_string_iface_id(x: String) -> String {
    let _a = p("fixture.rs:569:4 flow_arg_string_iface_id");
    x
}

mod flow_arg_string_iface_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_iface_id(x: String) -> String;
    }
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:588:8 CtxImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_iface_ffi::flow_arg_string_iface_id(a) };
        sink_string(r);
    }
}

pub fn flow_arg_string_iface() {
    let _a = p("fixture.rs:597:8 flow_arg_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_field_id")]
extern "C"
fn flow_arg_string_field_id(x: String) -> String {
    let _a = p("fixture.rs:607:4 flow_arg_string_field_id");
    x
}

mod flow_arg_string_field_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_field_id(x: String) -> String;
    }
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_arg_string_field() {
    let _a = p("fixture.rs:623:8 flow_arg_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_field_ffi::flow_arg_string_field_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_elem_id")]
extern "C"
fn flow_arg_string_elem_id(x: String) -> String {
    let _a = p("fixture.rs:638:4 flow_arg_string_elem_id");
    x
}

mod flow_arg_string_elem_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_elem_id(x: String) -> String;
    }
}

pub fn flow_arg_string_elem() {
    let _a = p("fixture.rs:650:8 flow_arg_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_elem_ffi::flow_arg_string_elem_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_ref_id")]
extern "C"
fn flow_arg_string_ref_id(x: String) -> String {
    let _a = p("fixture.rs:664:4 flow_arg_string_ref_id");
    x
}

mod flow_arg_string_ref_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_ref_id(x: String) -> String;
    }
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:676:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_arg_string_ref() {
    let _a = p("fixture.rs:681:8 flow_arg_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let r = unsafe { flow_arg_string_ref_ffi::flow_arg_string_ref_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_call_id")]
extern "C"
fn ctrl_2_call_id(x: String) -> String {
    let _a = p("fixture.rs:696:4 ctrl_2_call_id");
    x
}

mod ctrl_2_call_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_call_id(x: String) -> String;
    }
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:708:8 ctx_call_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_call_ffi::ctrl_2_call_id(a) };
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:716:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_generic_id")]
extern "C"
fn ctrl_2_generic_id(x: String) -> String {
    let _a = p("fixture.rs:725:4 ctrl_2_generic_id");
    x
}

mod ctrl_2_generic_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_generic_id(x: String) -> String;
    }
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:737:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:743:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_generic_ffi::ctrl_2_generic_id(a) };
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:752:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:758:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_closure_id")]
extern "C"
fn ctrl_2_closure_id(x: String) -> String {
    let _a = p("fixture.rs:767:4 ctrl_2_closure_id");
    x
}

mod ctrl_2_closure_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_closure_id(x: String) -> String;
    }
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:779:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:782:18 closure");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_closure_ffi::ctrl_2_closure_id(a) };
        sink_string(r);
    };
    ctx_cl();
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_iface_id")]
extern "C"
fn ctrl_2_iface_id(x: String) -> String {
    let _a = p("fixture.rs:795:4 ctrl_2_iface_id");
    x
}

mod ctrl_2_iface_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_iface_id(x: String) -> String;
    }
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:814:8 CtxImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_iface_ffi::ctrl_2_iface_id(a) };
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:823:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_field_id")]
extern "C"
fn ctrl_2_field_id(x: String) -> String {
    let _a = p("fixture.rs:833:4 ctrl_2_field_id");
    x
}

mod ctrl_2_field_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_field_id(x: String) -> String;
    }
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:849:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_field_ffi::ctrl_2_field_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_elem_id")]
extern "C"
fn ctrl_2_elem_id(x: String) -> String {
    let _a = p("fixture.rs:864:4 ctrl_2_elem_id");
    x
}

mod ctrl_2_elem_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_elem_id(x: String) -> String;
    }
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:876:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_elem_ffi::ctrl_2_elem_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_ref_id")]
extern "C"
fn ctrl_2_ref_id(x: String) -> String {
    let _a = p("fixture.rs:890:4 ctrl_2_ref_id");
    x
}

mod ctrl_2_ref_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_ref_id(x: String) -> String;
    }
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:902:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:907:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let r = unsafe { ctrl_2_ref_ffi::ctrl_2_ref_id(a) };
    sink_string(r);
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_bound_id")]
extern "C"
fn flow_arg_bound_id(x: i64) -> i64 {
    let _a = p("fixture.rs:922:4 flow_arg_bound_id");
    x
}

mod flow_arg_bound_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_bound_id(x: i64) -> i64;
    }
}

pub fn flow_arg_bound() {
    let _a = p("fixture.rs:934:8 flow_arg_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:940:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:952:8 CtxBoundImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_bound_ffi::flow_arg_bound_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_impl_arg_id")]
extern "C"
fn flow_arg_impl_arg_id(x: i64) -> i64 {
    let _a = p("fixture.rs:964:4 flow_arg_impl_arg_id");
    x
}

mod flow_arg_impl_arg_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_impl_arg_id(x: i64) -> i64;
    }
}

pub fn flow_arg_impl_arg() {
    let _a = p("fixture.rs:976:8 flow_arg_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:982:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:994:8 CtxImplArgImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_impl_arg_ffi::flow_arg_impl_arg_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_impl_ret_id")]
extern "C"
fn flow_arg_impl_ret_id(x: i64) -> i64 {
    let _a = p("fixture.rs:1006:4 flow_arg_impl_ret_id");
    x
}

mod flow_arg_impl_ret_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_impl_ret_id(x: i64) -> i64;
    }
}

pub fn flow_arg_impl_ret() {
    let _a = p("fixture.rs:1018:8 flow_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1025:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1037:8 CtxMakeImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_impl_ret_ffi::flow_arg_impl_ret_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_bound_dyn_id")]
extern "C"
fn flow_arg_bound_dyn_id(x: i64) -> i64 {
    let _a = p("fixture.rs:1049:4 flow_arg_bound_dyn_id");
    x
}

mod flow_arg_bound_dyn_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_bound_dyn_id(x: i64) -> i64;
    }
}

pub fn flow_arg_bound_dyn() {
    let _a = p("fixture.rs:1061:8 flow_arg_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1067:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1079:8 CtxDynImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let r = unsafe { flow_arg_bound_dyn_ffi::flow_arg_bound_dyn_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_bound_id")]
extern "C"
fn ctrl_1_bound_id(x: i64) -> i64 {
    let _a = p("fixture.rs:1091:4 ctrl_1_bound_id");
    x
}

mod ctrl_1_bound_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_bound_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1103:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1109:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1121:8 CtxBoundImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_bound_ffi::ctrl_1_bound_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_impl_arg_id")]
extern "C"
fn ctrl_1_impl_arg_id(x: i64) -> i64 {
    let _a = p("fixture.rs:1133:4 ctrl_1_impl_arg_id");
    x
}

mod ctrl_1_impl_arg_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_impl_arg_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1145:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1151:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1163:8 CtxImplArgImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_impl_arg_ffi::ctrl_1_impl_arg_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_impl_ret_id")]
extern "C"
fn ctrl_1_impl_ret_id(x: i64) -> i64 {
    let _a = p("fixture.rs:1175:4 ctrl_1_impl_ret_id");
    x
}

mod ctrl_1_impl_ret_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_impl_ret_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1187:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1194:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1206:8 CtxMakeImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_impl_ret_ffi::ctrl_1_impl_ret_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_1_bound_dyn_id")]
extern "C"
fn ctrl_1_bound_dyn_id(x: i64) -> i64 {
    let _a = p("fixture.rs:1218:4 ctrl_1_bound_dyn_id");
    x
}

mod ctrl_1_bound_dyn_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_1_bound_dyn_id(x: i64) -> i64;
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1230:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1236:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1248:8 CtxDynImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let r = unsafe { ctrl_1_bound_dyn_ffi::ctrl_1_bound_dyn_id(a) };
        sink(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_bound_id")]
extern "C"
fn flow_arg_string_bound_id(x: String) -> String {
    let _a = p("fixture.rs:1260:4 flow_arg_string_bound_id");
    x
}

mod flow_arg_string_bound_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_bound_id(x: String) -> String;
    }
}

pub fn flow_arg_string_bound() {
    let _a = p("fixture.rs:1272:8 flow_arg_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1278:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1290:8 CtxBoundImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_bound_ffi::flow_arg_string_bound_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_impl_arg_id")]
extern "C"
fn flow_arg_string_impl_arg_id(x: String) -> String {
    let _a = p("fixture.rs:1302:4 flow_arg_string_impl_arg_id");
    x
}

mod flow_arg_string_impl_arg_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_impl_arg_id(x: String) -> String;
    }
}

pub fn flow_arg_string_impl_arg() {
    let _a = p("fixture.rs:1314:8 flow_arg_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1320:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1332:8 CtxImplArgImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_impl_arg_ffi::flow_arg_string_impl_arg_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_impl_ret_id")]
extern "C"
fn flow_arg_string_impl_ret_id(x: String) -> String {
    let _a = p("fixture.rs:1344:4 flow_arg_string_impl_ret_id");
    x
}

mod flow_arg_string_impl_ret_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_impl_ret_id(x: String) -> String;
    }
}

pub fn flow_arg_string_impl_ret() {
    let _a = p("fixture.rs:1356:8 flow_arg_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1363:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1375:8 CtxMakeImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_impl_ret_ffi::flow_arg_string_impl_ret_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "flow_arg_string_bound_dyn_id")]
extern "C"
fn flow_arg_string_bound_dyn_id(x: String) -> String {
    let _a = p("fixture.rs:1387:4 flow_arg_string_bound_dyn_id");
    x
}

mod flow_arg_string_bound_dyn_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn flow_arg_string_bound_dyn_id(x: String) -> String;
    }
}

pub fn flow_arg_string_bound_dyn() {
    let _a = p("fixture.rs:1399:8 flow_arg_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1405:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1417:8 CtxDynImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let r = unsafe { flow_arg_string_bound_dyn_ffi::flow_arg_string_bound_dyn_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_bound_id")]
extern "C"
fn ctrl_2_bound_id(x: String) -> String {
    let _a = p("fixture.rs:1429:4 ctrl_2_bound_id");
    x
}

mod ctrl_2_bound_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_bound_id(x: String) -> String;
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1441:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1447:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1459:8 CtxBoundImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_bound_ffi::ctrl_2_bound_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_impl_arg_id")]
extern "C"
fn ctrl_2_impl_arg_id(x: String) -> String {
    let _a = p("fixture.rs:1471:4 ctrl_2_impl_arg_id");
    x
}

mod ctrl_2_impl_arg_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_impl_arg_id(x: String) -> String;
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1483:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1489:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1501:8 CtxImplArgImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_impl_arg_ffi::ctrl_2_impl_arg_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_impl_ret_id")]
extern "C"
fn ctrl_2_impl_ret_id(x: String) -> String {
    let _a = p("fixture.rs:1513:4 ctrl_2_impl_ret_id");
    x
}

mod ctrl_2_impl_ret_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_impl_ret_id(x: String) -> String;
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1525:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1532:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1544:8 CtxMakeImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_impl_ret_ffi::ctrl_2_impl_ret_id(a) };
        sink_string(r);
    }
}

#[allow(improper_ctypes_definitions)]
#[unsafe(export_name = "ctrl_2_bound_dyn_id")]
extern "C"
fn ctrl_2_bound_dyn_id(x: String) -> String {
    let _a = p("fixture.rs:1556:4 ctrl_2_bound_dyn_id");
    x
}

mod ctrl_2_bound_dyn_ffi {
    #[allow(improper_ctypes)]
    unsafe extern "C" {
        pub unsafe fn ctrl_2_bound_dyn_id(x: String) -> String;
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1568:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1574:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1586:8 CtxDynImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let r = unsafe { ctrl_2_bound_dyn_ffi::ctrl_2_bound_dyn_id(a) };
        sink_string(r);
    }
}
