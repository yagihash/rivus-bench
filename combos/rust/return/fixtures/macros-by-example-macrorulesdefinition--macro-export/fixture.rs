use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

#[macro_export]
macro_rules! flow_macro_export_arg_call_exp {
    ($e:expr) => { $e };
}

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:20:8 ctx_call_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_call_exp!(y);
    let r = crate::flow_macro_export_arg_call_exp!(x);
    r
}

pub fn flow_macro_export_arg_call() {
    let _a = p("fixture.rs:29:8 flow_macro_export_arg_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_generic_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_generic() {
    let _a = p("fixture.rs:41:8 flow_macro_export_arg_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:48:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_generic_exp!(y);
    let r = crate::flow_macro_export_arg_generic_exp!(x);
    r
}

pub fn flow_macro_export_arg_file() {
    let _a = p("fixture.rs:58:8 flow_macro_export_arg_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_macro_export_arg_pkg() {
    let _a = p("fixture.rs:65:8 flow_macro_export_arg_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

#[macro_export]
macro_rules! flow_macro_export_arg_closure_exp {
    ($e:expr) => { $e };
}

pub fn flow_macro_export_arg_closure() {
    let _a = p("fixture.rs:77:8 flow_macro_export_arg_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:80:18 closure");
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
        let _a = p("fixture.rs:104:8 CtxImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_iface_exp!(y);
        let r = crate::flow_macro_export_arg_iface_exp!(x);
        r
    }
}

pub fn flow_macro_export_arg_iface() {
    let _a = p("fixture.rs:114:8 flow_macro_export_arg_iface");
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
        let _a = p("fixture.rs:132:8 CtxBoxE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let other = crate::flow_macro_export_arg_field_exp!(y);
        let r = crate::flow_macro_export_arg_field_exp!(x);
        self.f = r;
    }
}

pub fn flow_macro_export_arg_field() {
    let _a = p("fixture.rs:142:8 flow_macro_export_arg_field");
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
    let _a = p("fixture.rs:156:8 ctx_elem_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_elem_exp!(y);
    let r = crate::flow_macro_export_arg_elem_exp!(x);
    [r]
}

pub fn flow_macro_export_arg_elem() {
    let _a = p("fixture.rs:165:8 flow_macro_export_arg_elem");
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
    let _a = p("fixture.rs:178:8 ctx_out_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let other = crate::flow_macro_export_arg_ref_exp!(y);
    let r = crate::flow_macro_export_arg_ref_exp!(x);
    *ctx_o = r;
}

pub fn flow_macro_export_arg_ref() {
    let _a = p("fixture.rs:187:8 flow_macro_export_arg_ref");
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
    let _a = p("fixture.rs:201:8 ctx_call_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_call_exp!(y);
    let r = crate::ctrl_1_call_exp!(x);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:210:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

#[macro_export]
macro_rules! ctrl_1_generic_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:222:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:229:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_generic_exp!(y);
    let r = crate::ctrl_1_generic_exp!(x);
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:239:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:246:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

#[macro_export]
macro_rules! ctrl_1_closure_exp {
    ($e:expr) => { $e };
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:258:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:261:18 closure");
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
        let _a = p("fixture.rs:285:8 CtxImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_iface_exp!(y);
        let r = crate::ctrl_1_iface_exp!(x);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:295:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:313:8 CtxBoxC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let other = crate::ctrl_1_field_exp!(y);
        let r = crate::ctrl_1_field_exp!(x);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:323:8 ctrl_1_field");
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
    let _a = p("fixture.rs:337:8 ctx_elem_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_elem_exp!(y);
    let r = crate::ctrl_1_elem_exp!(x);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:346:8 ctrl_1_elem");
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
    let _a = p("fixture.rs:359:8 ctx_out_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let other = crate::ctrl_1_ref_exp!(y);
    let r = crate::ctrl_1_ref_exp!(x);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:368:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
