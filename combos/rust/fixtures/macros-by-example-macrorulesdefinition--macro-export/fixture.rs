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
