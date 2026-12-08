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
