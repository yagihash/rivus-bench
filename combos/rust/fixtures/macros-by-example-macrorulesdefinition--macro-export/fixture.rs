use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

#[macro_export]
macro_rules! flow_macro_export_arg_call_exp {
    ($e:expr) => { $e };
}

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:20:8 ctx_call_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_call_exp!(y);
    let r = crate::flow_macro_export_arg_call_exp!(x);
    sink(r);
}

pub fn flow_macro_export_arg_call() {
    let _a = p("fixture.rs:29:8 flow_macro_export_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

#[macro_export]
macro_rules! flow_macro_export_arg_generic_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_generic() {
    let _a = p("fixture.rs:40:8 flow_macro_export_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:46:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_generic_exp!(y);
    let r = crate::flow_macro_export_arg_generic_exp!(x);
    sink(r);
}

pub fn flow_macro_export_arg_file() {
    let _a = p("fixture.rs:56:8 flow_macro_export_arg_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_macro_export_arg_pkg() {
    let _a = p("fixture.rs:62:8 flow_macro_export_arg_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

#[macro_export]
macro_rules! flow_macro_export_arg_closure_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_closure() {
    let _a = p("fixture.rs:73:8 flow_macro_export_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:76:18 closure");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_closure_exp!(y);
        let r = crate::flow_macro_export_arg_closure_exp!(x);
        sink(r);
    };
    ctx_cl();
}

#[macro_export]
macro_rules! flow_macro_export_arg_iface_exp {
    ($e:expr) => { $e };
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:99:8 CtxImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_iface_exp!(y);
        let r = crate::flow_macro_export_arg_iface_exp!(x);
        sink(r);
    }
}

pub fn flow_macro_export_arg_iface() {
    let _a = p("fixture.rs:109:8 flow_macro_export_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

#[macro_export]
macro_rules! flow_macro_export_arg_field_exp {
    ($e:expr) => { $e };
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_macro_export_arg_field() {
    let _a = p("fixture.rs:125:8 flow_macro_export_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_field_exp!(y);
    let r = crate::flow_macro_export_arg_field_exp!(x);
    sink(r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_elem_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_elem() {
    let _a = p("fixture.rs:143:8 flow_macro_export_arg_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_elem_exp!(y);
    let r = crate::flow_macro_export_arg_elem_exp!(x);
    sink(r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_ref_exp {
    ($e:expr) => { $e };
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:160:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_macro_export_arg_ref() {
    let _a = p("fixture.rs:165:8 flow_macro_export_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_ref_exp!(y);
    let r = crate::flow_macro_export_arg_ref_exp!(x);
    sink(r);
}

#[macro_export]
macro_rules! ctrl_1_call_exp {
    ($e:expr) => { $e };
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:183:8 ctx_call_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_call_exp!(y);
    let r = crate::ctrl_1_call_exp!(x);
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:192:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

#[macro_export]
macro_rules! ctrl_1_generic_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:203:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:209:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_generic_exp!(y);
    let r = crate::ctrl_1_generic_exp!(x);
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:219:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:225:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

#[macro_export]
macro_rules! ctrl_1_closure_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:236:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:239:18 closure");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_closure_exp!(y);
        let r = crate::ctrl_1_closure_exp!(x);
        sink(r);
    };
    ctx_cl();
}

#[macro_export]
macro_rules! ctrl_1_iface_exp {
    ($e:expr) => { $e };
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:262:8 CtxImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_iface_exp!(y);
        let r = crate::ctrl_1_iface_exp!(x);
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:272:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

#[macro_export]
macro_rules! ctrl_1_field_exp {
    ($e:expr) => { $e };
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:288:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_field_exp!(y);
    let r = crate::ctrl_1_field_exp!(x);
    sink(r);
}

#[macro_export]
macro_rules! ctrl_1_elem_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:306:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_elem_exp!(y);
    let r = crate::ctrl_1_elem_exp!(x);
    sink(r);
}

#[macro_export]
macro_rules! ctrl_1_ref_exp {
    ($e:expr) => { $e };
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:323:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:328:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_ref_exp!(y);
    let r = crate::ctrl_1_ref_exp!(x);
    sink(r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_call_exp {
    ($e:expr) => { $e };
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:346:8 ctx_call_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let other = crate::flow_macro_export_arg_string_call_exp!(y);
    let r = crate::flow_macro_export_arg_string_call_exp!(x);
    sink_string(r);
}

pub fn flow_macro_export_arg_string_call() {
    let _a = p("fixture.rs:355:8 flow_macro_export_arg_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_generic_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_string_generic() {
    let _a = p("fixture.rs:366:8 flow_macro_export_arg_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:372:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let other = crate::flow_macro_export_arg_string_generic_exp!(y);
    let r = crate::flow_macro_export_arg_string_generic_exp!(x);
    sink_string(r);
}

pub fn flow_macro_export_arg_string_file() {
    let _a = p("fixture.rs:382:8 flow_macro_export_arg_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_macro_export_arg_string_pkg() {
    let _a = p("fixture.rs:388:8 flow_macro_export_arg_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_closure_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_string_closure() {
    let _a = p("fixture.rs:399:8 flow_macro_export_arg_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:402:18 closure");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let other = crate::flow_macro_export_arg_string_closure_exp!(y);
        let r = crate::flow_macro_export_arg_string_closure_exp!(x);
        sink_string(r);
    };
    ctx_cl();
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_iface_exp {
    ($e:expr) => { $e };
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:425:8 CtxImplSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let other = crate::flow_macro_export_arg_string_iface_exp!(y);
        let r = crate::flow_macro_export_arg_string_iface_exp!(x);
        sink_string(r);
    }
}

pub fn flow_macro_export_arg_string_iface() {
    let _a = p("fixture.rs:435:8 flow_macro_export_arg_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_field_exp {
    ($e:expr) => { $e };
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_macro_export_arg_string_field() {
    let _a = p("fixture.rs:451:8 flow_macro_export_arg_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let other = crate::flow_macro_export_arg_string_field_exp!(y);
    let r = crate::flow_macro_export_arg_string_field_exp!(x);
    sink_string(r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_elem_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_string_elem() {
    let _a = p("fixture.rs:469:8 flow_macro_export_arg_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let other = crate::flow_macro_export_arg_string_elem_exp!(y);
    let r = crate::flow_macro_export_arg_string_elem_exp!(x);
    sink_string(r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_ref_exp {
    ($e:expr) => { $e };
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:486:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_macro_export_arg_string_ref() {
    let _a = p("fixture.rs:491:8 flow_macro_export_arg_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let other = crate::flow_macro_export_arg_string_ref_exp!(y);
    let r = crate::flow_macro_export_arg_string_ref_exp!(x);
    sink_string(r);
}

#[macro_export]
macro_rules! ctrl_2_call_exp {
    ($e:expr) => { $e };
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:509:8 ctx_call_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let other = crate::ctrl_2_call_exp!(y);
    let r = crate::ctrl_2_call_exp!(x);
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:518:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

#[macro_export]
macro_rules! ctrl_2_generic_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:529:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:535:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let other = crate::ctrl_2_generic_exp!(y);
    let r = crate::ctrl_2_generic_exp!(x);
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:545:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:551:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

#[macro_export]
macro_rules! ctrl_2_closure_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:562:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:565:18 closure");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let other = crate::ctrl_2_closure_exp!(y);
        let r = crate::ctrl_2_closure_exp!(x);
        sink_string(r);
    };
    ctx_cl();
}

#[macro_export]
macro_rules! ctrl_2_iface_exp {
    ($e:expr) => { $e };
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:588:8 CtxImplSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let other = crate::ctrl_2_iface_exp!(y);
        let r = crate::ctrl_2_iface_exp!(x);
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:598:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

#[macro_export]
macro_rules! ctrl_2_field_exp {
    ($e:expr) => { $e };
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:614:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let other = crate::ctrl_2_field_exp!(y);
    let r = crate::ctrl_2_field_exp!(x);
    sink_string(r);
}

#[macro_export]
macro_rules! ctrl_2_elem_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:632:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let other = crate::ctrl_2_elem_exp!(y);
    let r = crate::ctrl_2_elem_exp!(x);
    sink_string(r);
}

#[macro_export]
macro_rules! ctrl_2_ref_exp {
    ($e:expr) => { $e };
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:649:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:654:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let other = crate::ctrl_2_ref_exp!(y);
    let r = crate::ctrl_2_ref_exp!(x);
    sink_string(r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_bound_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_bound() {
    let _a = p("fixture.rs:672:8 flow_macro_export_arg_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:678:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:690:8 CtxBoundImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_bound_exp!(y);
        let r = crate::flow_macro_export_arg_bound_exp!(x);
        sink(r);
    }
}

#[macro_export]
macro_rules! flow_macro_export_arg_impl_arg_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_impl_arg() {
    let _a = p("fixture.rs:705:8 flow_macro_export_arg_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:711:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:723:8 CtxImplArgImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_impl_arg_exp!(y);
        let r = crate::flow_macro_export_arg_impl_arg_exp!(x);
        sink(r);
    }
}

#[macro_export]
macro_rules! flow_macro_export_arg_impl_ret_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_impl_ret() {
    let _a = p("fixture.rs:738:8 flow_macro_export_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:745:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:757:8 CtxMakeImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_impl_ret_exp!(y);
        let r = crate::flow_macro_export_arg_impl_ret_exp!(x);
        sink(r);
    }
}

#[macro_export]
macro_rules! flow_macro_export_arg_bound_dyn_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_bound_dyn() {
    let _a = p("fixture.rs:772:8 flow_macro_export_arg_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:778:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:790:8 CtxDynImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_bound_dyn_exp!(y);
        let r = crate::flow_macro_export_arg_bound_dyn_exp!(x);
        sink(r);
    }
}

#[macro_export]
macro_rules! ctrl_1_bound_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:805:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:811:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:823:8 CtxBoundImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_bound_exp!(y);
        let r = crate::ctrl_1_bound_exp!(x);
        sink(r);
    }
}

#[macro_export]
macro_rules! ctrl_1_impl_arg_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:838:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:844:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:856:8 CtxImplArgImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_impl_arg_exp!(y);
        let r = crate::ctrl_1_impl_arg_exp!(x);
        sink(r);
    }
}

#[macro_export]
macro_rules! ctrl_1_impl_ret_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:871:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:878:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:890:8 CtxMakeImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_impl_ret_exp!(y);
        let r = crate::ctrl_1_impl_ret_exp!(x);
        sink(r);
    }
}

#[macro_export]
macro_rules! ctrl_1_bound_dyn_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:905:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:911:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:923:8 CtxDynImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_bound_dyn_exp!(y);
        let r = crate::ctrl_1_bound_dyn_exp!(x);
        sink(r);
    }
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_bound_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_string_bound() {
    let _a = p("fixture.rs:938:8 flow_macro_export_arg_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:944:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:956:8 CtxBoundImplSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let other = crate::flow_macro_export_arg_string_bound_exp!(y);
        let r = crate::flow_macro_export_arg_string_bound_exp!(x);
        sink_string(r);
    }
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_impl_arg_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_string_impl_arg() {
    let _a = p("fixture.rs:971:8 flow_macro_export_arg_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:977:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:989:8 CtxImplArgImplSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let other = crate::flow_macro_export_arg_string_impl_arg_exp!(y);
        let r = crate::flow_macro_export_arg_string_impl_arg_exp!(x);
        sink_string(r);
    }
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_impl_ret_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_string_impl_ret() {
    let _a = p("fixture.rs:1004:8 flow_macro_export_arg_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1011:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1023:8 CtxMakeImplSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let other = crate::flow_macro_export_arg_string_impl_ret_exp!(y);
        let r = crate::flow_macro_export_arg_string_impl_ret_exp!(x);
        sink_string(r);
    }
}

#[macro_export]
macro_rules! flow_macro_export_arg_string_bound_dyn_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_string_bound_dyn() {
    let _a = p("fixture.rs:1038:8 flow_macro_export_arg_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1044:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1056:8 CtxDynImplSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let other = crate::flow_macro_export_arg_string_bound_dyn_exp!(y);
        let r = crate::flow_macro_export_arg_string_bound_dyn_exp!(x);
        sink_string(r);
    }
}

#[macro_export]
macro_rules! ctrl_2_bound_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1071:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1077:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1089:8 CtxBoundImplSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let other = crate::ctrl_2_bound_exp!(y);
        let r = crate::ctrl_2_bound_exp!(x);
        sink_string(r);
    }
}

#[macro_export]
macro_rules! ctrl_2_impl_arg_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1104:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1110:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1122:8 CtxImplArgImplSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let other = crate::ctrl_2_impl_arg_exp!(y);
        let r = crate::ctrl_2_impl_arg_exp!(x);
        sink_string(r);
    }
}

#[macro_export]
macro_rules! ctrl_2_impl_ret_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1137:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1144:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1156:8 CtxMakeImplSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let other = crate::ctrl_2_impl_ret_exp!(y);
        let r = crate::ctrl_2_impl_ret_exp!(x);
        sink_string(r);
    }
}

#[macro_export]
macro_rules! ctrl_2_bound_dyn_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1171:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1177:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1189:8 CtxDynImplSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let other = crate::ctrl_2_bound_dyn_exp!(y);
        let r = crate::ctrl_2_bound_dyn_exp!(x);
        sink_string(r);
    }
}
