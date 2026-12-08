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

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:17:8 ctx_call_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_call_exp!(y);
    let r = crate::flow_macro_export_arg_call_exp!(x);
    r
}

pub fn flow_macro_export_arg_call() {
    let _a = p("fixture.rs:26:8 flow_macro_export_arg_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_generic_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_generic() {
    let _a = p("fixture.rs:38:8 flow_macro_export_arg_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:45:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_generic_exp!(y);
    let r = crate::flow_macro_export_arg_generic_exp!(x);
    r
}

#[macro_export]
macro_rules! flow_macro_export_arg_closure_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_closure() {
    let _a = p("fixture.rs:60:8 flow_macro_export_arg_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:63:18 closure");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_closure_exp!(y);
        let r = crate::flow_macro_export_arg_closure_exp!(x);
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_iface_exp {
    ($e:expr) => { $e };
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:87:8 CtxImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_iface_exp!(y);
        let r = crate::flow_macro_export_arg_iface_exp!(x);
        r
    }
}

pub fn flow_macro_export_arg_iface() {
    let _a = p("fixture.rs:97:8 flow_macro_export_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

#[macro_export]
macro_rules! flow_macro_export_arg_field_exp {
    ($e:expr) => { $e };
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:115:8 CtxBoxE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_field_exp!(y);
        let r = crate::flow_macro_export_arg_field_exp!(x);
        self.f = r;
    }
}

pub fn flow_macro_export_arg_field() {
    let _a = p("fixture.rs:125:8 flow_macro_export_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_elem_exp {
    ($e:expr) => { $e };
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:139:8 ctx_elem_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_elem_exp!(y);
    let r = crate::flow_macro_export_arg_elem_exp!(x);
    [r]
}

pub fn flow_macro_export_arg_elem() {
    let _a = p("fixture.rs:148:8 flow_macro_export_arg_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_ref_exp {
    ($e:expr) => { $e };
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:161:8 ctx_out_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_ref_exp!(y);
    let r = crate::flow_macro_export_arg_ref_exp!(x);
    *ctx_o = r;
}

pub fn flow_macro_export_arg_ref() {
    let _a = p("fixture.rs:170:8 flow_macro_export_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

#[macro_export]
macro_rules! ctrl_1_call_exp {
    ($e:expr) => { $e };
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:184:8 ctx_call_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_call_exp!(y);
    let r = crate::ctrl_1_call_exp!(x);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:193:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

#[macro_export]
macro_rules! ctrl_1_generic_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:205:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:212:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_generic_exp!(y);
    let r = crate::ctrl_1_generic_exp!(x);
    r
}

#[macro_export]
macro_rules! ctrl_1_closure_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:227:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:230:18 closure");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_closure_exp!(y);
        let r = crate::ctrl_1_closure_exp!(x);
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

#[macro_export]
macro_rules! ctrl_1_iface_exp {
    ($e:expr) => { $e };
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:254:8 CtxImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_iface_exp!(y);
        let r = crate::ctrl_1_iface_exp!(x);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:264:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

#[macro_export]
macro_rules! ctrl_1_field_exp {
    ($e:expr) => { $e };
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:282:8 CtxBoxC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_field_exp!(y);
        let r = crate::ctrl_1_field_exp!(x);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:292:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

#[macro_export]
macro_rules! ctrl_1_elem_exp {
    ($e:expr) => { $e };
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:306:8 ctx_elem_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_elem_exp!(y);
    let r = crate::ctrl_1_elem_exp!(x);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:315:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

#[macro_export]
macro_rules! ctrl_1_ref_exp {
    ($e:expr) => { $e };
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:328:8 ctx_out_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_ref_exp!(y);
    let r = crate::ctrl_1_ref_exp!(x);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:337:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
