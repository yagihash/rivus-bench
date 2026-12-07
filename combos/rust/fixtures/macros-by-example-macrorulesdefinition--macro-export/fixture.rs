use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[macro_export]
macro_rules! flow_macro_export_arg_call_exp {
    ($e:expr) => { $e };
}

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:17:8 ctx_call_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_call_exp!(y);
    let r = crate::flow_macro_export_arg_call_exp!(x);
    sink(r);
}

pub fn flow_macro_export_arg_call() {
    let _a = p("fixture.rs:26:8 flow_macro_export_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

#[macro_export]
macro_rules! flow_macro_export_arg_generic_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_generic() {
    let _a = p("fixture.rs:37:8 flow_macro_export_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:43:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_generic_exp!(y);
    let r = crate::flow_macro_export_arg_generic_exp!(x);
    sink(r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_closure_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_closure() {
    let _a = p("fixture.rs:58:8 flow_macro_export_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:61:18 closure");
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
        let _a = p("fixture.rs:84:8 CtxImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_iface_exp!(y);
        let r = crate::flow_macro_export_arg_iface_exp!(x);
        sink(r);
    }
}

pub fn flow_macro_export_arg_iface() {
    let _a = p("fixture.rs:94:8 flow_macro_export_arg_iface");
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
    let _a = p("fixture.rs:110:8 flow_macro_export_arg_field");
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
    let _a = p("fixture.rs:128:8 flow_macro_export_arg_elem");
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
    let _a = p("fixture.rs:145:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_macro_export_arg_ref() {
    let _a = p("fixture.rs:150:8 flow_macro_export_arg_ref");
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
    let _a = p("fixture.rs:168:8 ctx_call_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_call_exp!(y);
    let r = crate::ctrl_1_call_exp!(x);
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:177:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

#[macro_export]
macro_rules! ctrl_1_generic_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:188:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:194:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_generic_exp!(y);
    let r = crate::ctrl_1_generic_exp!(x);
    sink(r);
}

#[macro_export]
macro_rules! ctrl_1_closure_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:209:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:212:18 closure");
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
        let _a = p("fixture.rs:235:8 CtxImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_iface_exp!(y);
        let r = crate::ctrl_1_iface_exp!(x);
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:245:8 ctrl_1_iface");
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
    let _a = p("fixture.rs:261:8 ctrl_1_field");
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
    let _a = p("fixture.rs:279:8 ctrl_1_elem");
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
    let _a = p("fixture.rs:296:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:301:8 ctrl_1_ref");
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
