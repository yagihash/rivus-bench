use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

fn flow_elem_call_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:15:4 flow_elem_call_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:21:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_call_first(arr);
    sink(r);
}

pub fn flow_elem_call() {
    let _a = p("fixture.rs:30:8 flow_elem_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

fn flow_elem_generic_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:36:4 flow_elem_generic_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_generic() {
    let _a = p("fixture.rs:42:8 flow_elem_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:48:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_generic_first(arr);
    sink(r);
}

pub fn flow_elem_file() {
    let _a = p("fixture.rs:58:8 flow_elem_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_elem_pkg() {
    let _a = p("fixture.rs:64:8 flow_elem_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

fn flow_elem_closure_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:70:4 flow_elem_closure_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_closure() {
    let _a = p("fixture.rs:76:8 flow_elem_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:79:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_closure_first(arr);
        sink(r);
    };
    ctx_cl();
}

fn flow_elem_iface_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:90:4 flow_elem_iface_first");
    let _n = N;
    a[0].clone()
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:103:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_iface_first(arr);
        sink(r);
    }
}

pub fn flow_elem_iface() {
    let _a = p("fixture.rs:113:8 flow_elem_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

fn flow_elem_field_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:120:4 flow_elem_field_first");
    let _n = N;
    a[0].clone()
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_elem_field() {
    let _a = p("fixture.rs:130:8 flow_elem_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_field_first(arr);
    sink(r);
}

fn flow_elem_elem_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:143:4 flow_elem_elem_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_elem() {
    let _a = p("fixture.rs:149:8 flow_elem_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_elem_first(arr);
    sink(r);
}

fn flow_elem_ref_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:161:4 flow_elem_ref_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:167:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_elem_ref() {
    let _a = p("fixture.rs:172:8 flow_elem_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let arr: [i64; 2] = [a, u];
    let r = flow_elem_ref_first(arr);
    sink(r);
}

fn ctrl_1_call_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:185:4 ctrl_1_call_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:191:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_call_first(arr);
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:200:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

fn ctrl_1_generic_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:206:4 ctrl_1_generic_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:212:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:218:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_generic_first(arr);
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:228:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:234:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

fn ctrl_1_closure_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:240:4 ctrl_1_closure_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:246:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:249:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_closure_first(arr);
        sink(r);
    };
    ctx_cl();
}

fn ctrl_1_iface_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:260:4 ctrl_1_iface_first");
    let _n = N;
    a[0].clone()
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:273:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_iface_first(arr);
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:283:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

fn ctrl_1_field_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:290:4 ctrl_1_field_first");
    let _n = N;
    a[0].clone()
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:300:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_field_first(arr);
    sink(r);
}

fn ctrl_1_elem_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:313:4 ctrl_1_elem_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:319:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_elem_first(arr);
    sink(r);
}

fn ctrl_1_ref_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:331:4 ctrl_1_ref_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:337:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:342:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let arr: [i64; 2] = [a, u];
    let r = ctrl_1_ref_first(arr);
    sink(r);
}

fn flow_elem_string_call_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:355:4 flow_elem_string_call_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:361:8 ctx_call_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let arr: [String; 2] = [a, u];
    let r = flow_elem_string_call_first(arr);
    sink_string(r);
}

pub fn flow_elem_string_call() {
    let _a = p("fixture.rs:370:8 flow_elem_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

fn flow_elem_string_generic_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:376:4 flow_elem_string_generic_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_string_generic() {
    let _a = p("fixture.rs:382:8 flow_elem_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:388:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let arr: [String; 2] = [a, u];
    let r = flow_elem_string_generic_first(arr);
    sink_string(r);
}

pub fn flow_elem_string_file() {
    let _a = p("fixture.rs:398:8 flow_elem_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_elem_string_pkg() {
    let _a = p("fixture.rs:404:8 flow_elem_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

fn flow_elem_string_closure_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:410:4 flow_elem_string_closure_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_string_closure() {
    let _a = p("fixture.rs:416:8 flow_elem_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:419:18 closure");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let arr: [String; 2] = [a, u];
        let r = flow_elem_string_closure_first(arr);
        sink_string(r);
    };
    ctx_cl();
}

fn flow_elem_string_iface_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:430:4 flow_elem_string_iface_first");
    let _n = N;
    a[0].clone()
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:443:8 CtxImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let arr: [String; 2] = [a, u];
        let r = flow_elem_string_iface_first(arr);
        sink_string(r);
    }
}

pub fn flow_elem_string_iface() {
    let _a = p("fixture.rs:453:8 flow_elem_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

fn flow_elem_string_field_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:460:4 flow_elem_string_field_first");
    let _n = N;
    a[0].clone()
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_elem_string_field() {
    let _a = p("fixture.rs:470:8 flow_elem_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let arr: [String; 2] = [a, u];
    let r = flow_elem_string_field_first(arr);
    sink_string(r);
}

fn flow_elem_string_elem_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:483:4 flow_elem_string_elem_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_string_elem() {
    let _a = p("fixture.rs:489:8 flow_elem_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let arr: [String; 2] = [a, u];
    let r = flow_elem_string_elem_first(arr);
    sink_string(r);
}

fn flow_elem_string_ref_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:501:4 flow_elem_string_ref_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:507:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_elem_string_ref() {
    let _a = p("fixture.rs:512:8 flow_elem_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let arr: [String; 2] = [a, u];
    let r = flow_elem_string_ref_first(arr);
    sink_string(r);
}

fn ctrl_2_call_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:525:4 ctrl_2_call_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:531:8 ctx_call_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let arr: [String; 2] = [a, u];
    let r = ctrl_2_call_first(arr);
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:540:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

fn ctrl_2_generic_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:546:4 ctrl_2_generic_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:552:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:558:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let arr: [String; 2] = [a, u];
    let r = ctrl_2_generic_first(arr);
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:568:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:574:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

fn ctrl_2_closure_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:580:4 ctrl_2_closure_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:586:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:589:18 closure");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let arr: [String; 2] = [a, u];
        let r = ctrl_2_closure_first(arr);
        sink_string(r);
    };
    ctx_cl();
}

fn ctrl_2_iface_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:600:4 ctrl_2_iface_first");
    let _n = N;
    a[0].clone()
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:613:8 CtxImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let arr: [String; 2] = [a, u];
        let r = ctrl_2_iface_first(arr);
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:623:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

fn ctrl_2_field_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:630:4 ctrl_2_field_first");
    let _n = N;
    a[0].clone()
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:640:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let arr: [String; 2] = [a, u];
    let r = ctrl_2_field_first(arr);
    sink_string(r);
}

fn ctrl_2_elem_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:653:4 ctrl_2_elem_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:659:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let arr: [String; 2] = [a, u];
    let r = ctrl_2_elem_first(arr);
    sink_string(r);
}

fn ctrl_2_ref_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:671:4 ctrl_2_ref_first");
    let _n = N;
    a[0].clone()
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:677:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:682:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let arr: [String; 2] = [a, u];
    let r = ctrl_2_ref_first(arr);
    sink_string(r);
}

fn flow_elem_bound_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:695:4 flow_elem_bound_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_bound() {
    let _a = p("fixture.rs:701:8 flow_elem_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:707:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:719:8 CtxBoundImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_bound_first(arr);
        sink(r);
    }
}

fn flow_elem_impl_arg_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:729:4 flow_elem_impl_arg_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_impl_arg() {
    let _a = p("fixture.rs:735:8 flow_elem_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:741:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:753:8 CtxImplArgImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_impl_arg_first(arr);
        sink(r);
    }
}

fn flow_elem_impl_ret_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:763:4 flow_elem_impl_ret_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_impl_ret() {
    let _a = p("fixture.rs:769:8 flow_elem_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:776:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:788:8 CtxMakeImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_impl_ret_first(arr);
        sink(r);
    }
}

fn flow_elem_bound_dyn_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:798:4 flow_elem_bound_dyn_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_bound_dyn() {
    let _a = p("fixture.rs:804:8 flow_elem_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:810:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:822:8 CtxDynImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let arr: [i64; 2] = [a, u];
        let r = flow_elem_bound_dyn_first(arr);
        sink(r);
    }
}

fn ctrl_1_bound_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:832:4 ctrl_1_bound_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:838:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:844:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:856:8 CtxBoundImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_bound_first(arr);
        sink(r);
    }
}

fn ctrl_1_impl_arg_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:866:4 ctrl_1_impl_arg_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:872:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:878:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:890:8 CtxImplArgImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_impl_arg_first(arr);
        sink(r);
    }
}

fn ctrl_1_impl_ret_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:900:4 ctrl_1_impl_ret_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:906:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:913:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:925:8 CtxMakeImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_impl_ret_first(arr);
        sink(r);
    }
}

fn ctrl_1_bound_dyn_first<const N: usize>(a: [i64; N]) -> i64 {
    let _a = p("fixture.rs:935:4 ctrl_1_bound_dyn_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:941:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:947:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:959:8 CtxDynImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let arr: [i64; 2] = [a, u];
        let r = ctrl_1_bound_dyn_first(arr);
        sink(r);
    }
}

fn flow_elem_string_bound_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:969:4 flow_elem_string_bound_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_string_bound() {
    let _a = p("fixture.rs:975:8 flow_elem_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:981:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:993:8 CtxBoundImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let arr: [String; 2] = [a, u];
        let r = flow_elem_string_bound_first(arr);
        sink_string(r);
    }
}

fn flow_elem_string_impl_arg_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:1003:4 flow_elem_string_impl_arg_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_string_impl_arg() {
    let _a = p("fixture.rs:1009:8 flow_elem_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1015:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1027:8 CtxImplArgImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let arr: [String; 2] = [a, u];
        let r = flow_elem_string_impl_arg_first(arr);
        sink_string(r);
    }
}

fn flow_elem_string_impl_ret_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:1037:4 flow_elem_string_impl_ret_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_string_impl_ret() {
    let _a = p("fixture.rs:1043:8 flow_elem_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1050:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1062:8 CtxMakeImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let arr: [String; 2] = [a, u];
        let r = flow_elem_string_impl_ret_first(arr);
        sink_string(r);
    }
}

fn flow_elem_string_bound_dyn_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:1072:4 flow_elem_string_bound_dyn_first");
    let _n = N;
    a[0].clone()
}

pub fn flow_elem_string_bound_dyn() {
    let _a = p("fixture.rs:1078:8 flow_elem_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1084:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1096:8 CtxDynImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let arr: [String; 2] = [a, u];
        let r = flow_elem_string_bound_dyn_first(arr);
        sink_string(r);
    }
}

fn ctrl_2_bound_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:1106:4 ctrl_2_bound_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1112:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1118:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1130:8 CtxBoundImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let arr: [String; 2] = [a, u];
        let r = ctrl_2_bound_first(arr);
        sink_string(r);
    }
}

fn ctrl_2_impl_arg_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:1140:4 ctrl_2_impl_arg_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1146:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1152:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1164:8 CtxImplArgImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let arr: [String; 2] = [a, u];
        let r = ctrl_2_impl_arg_first(arr);
        sink_string(r);
    }
}

fn ctrl_2_impl_ret_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:1174:4 ctrl_2_impl_ret_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1180:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1187:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1199:8 CtxMakeImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let arr: [String; 2] = [a, u];
        let r = ctrl_2_impl_ret_first(arr);
        sink_string(r);
    }
}

fn ctrl_2_bound_dyn_first<const N: usize>(a: [String; N]) -> String {
    let _a = p("fixture.rs:1209:4 ctrl_2_bound_dyn_first");
    let _n = N;
    a[0].clone()
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1215:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1221:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1233:8 CtxDynImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let arr: [String; 2] = [a, u];
        let r = ctrl_2_bound_dyn_first(arr);
        sink_string(r);
    }
}
