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
