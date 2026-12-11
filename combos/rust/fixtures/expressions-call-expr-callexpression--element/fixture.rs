use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:17:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:28:8 flow_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:34:8 flow_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:40:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:43:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:54:8 flow_arg_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:60:8 flow_arg_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:66:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:69:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:71:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        let r = fs[0](a, b);
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:91:8 CtxImplE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:93:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        let r = fs[0](a, b);
        sink(r);
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:105:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:116:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:122:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:133:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:138:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:149:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:154:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:160:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:171:8 ctx_call_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:173:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:184:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:190:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:196:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:199:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:210:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:216:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:222:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:225:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:227:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        let r = fs[0](a, b);
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:247:8 CtxImplC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:249:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        let r = fs[0](a, b);
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:261:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:272:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:278:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:289:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:294:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:305:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:310:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:316:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    let r = fs[0](a, b);
    sink(r);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:327:8 ctx_call_se");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:329:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn flow_arg_string_call() {
    let _a = p("fixture.rs:340:8 flow_arg_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_arg_string_generic() {
    let _a = p("fixture.rs:346:8 flow_arg_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:352:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:355:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn flow_arg_string_file() {
    let _a = p("fixture.rs:366:8 flow_arg_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_arg_string_pkg() {
    let _a = p("fixture.rs:372:8 flow_arg_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_arg_string_closure() {
    let _a = p("fixture.rs:378:8 flow_arg_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:381:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:383:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let fs: [fn(String, String) -> String; 1] = [ov_first];
        let r = fs[0](a, b);
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:403:8 CtxImplSE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:405:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let fs: [fn(String, String) -> String; 1] = [ov_first];
        let r = fs[0](a, b);
        sink_string(r);
    }
}

pub fn flow_arg_string_iface() {
    let _a = p("fixture.rs:417:8 flow_arg_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_arg_string_field() {
    let _a = p("fixture.rs:428:8 flow_arg_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:434:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn flow_arg_string_elem() {
    let _a = p("fixture.rs:445:8 flow_arg_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:450:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:461:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_arg_string_ref() {
    let _a = p("fixture.rs:466:8 flow_arg_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:472:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:483:8 ctx_call_sc");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:485:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:496:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:502:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:508:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:511:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:522:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:528:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:534:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:537:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:539:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let fs: [fn(String, String) -> String; 1] = [ov_first];
        let r = fs[0](a, b);
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:559:8 CtxImplSC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:561:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let fs: [fn(String, String) -> String; 1] = [ov_first];
        let r = fs[0](a, b);
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:573:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:584:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:590:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:601:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:606:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:617:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:622:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:628:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let fs: [fn(String, String) -> String; 1] = [ov_first];
    let r = fs[0](a, b);
    sink_string(r);
}

pub fn flow_arg_bound() {
    let _a = p("fixture.rs:639:8 flow_arg_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:645:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:657:8 CtxBoundImplE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:659:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        let r = fs[0](a, b);
        sink(r);
    }
}

pub fn flow_arg_impl_arg() {
    let _a = p("fixture.rs:671:8 flow_arg_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:677:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:689:8 CtxImplArgImplE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:691:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        let r = fs[0](a, b);
        sink(r);
    }
}

pub fn flow_arg_impl_ret() {
    let _a = p("fixture.rs:703:8 flow_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:710:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:722:8 CtxMakeImplE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:724:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        let r = fs[0](a, b);
        sink(r);
    }
}

pub fn flow_arg_bound_dyn() {
    let _a = p("fixture.rs:736:8 flow_arg_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:742:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:754:8 CtxDynImplE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:756:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        let r = fs[0](a, b);
        sink(r);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:768:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:774:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:786:8 CtxBoundImplC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:788:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        let r = fs[0](a, b);
        sink(r);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:800:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:806:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:818:8 CtxImplArgImplC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:820:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        let r = fs[0](a, b);
        sink(r);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:832:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:839:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:851:8 CtxMakeImplC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:853:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        let r = fs[0](a, b);
        sink(r);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:865:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:871:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:883:8 CtxDynImplC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:885:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        let r = fs[0](a, b);
        sink(r);
    }
}

pub fn flow_arg_string_bound() {
    let _a = p("fixture.rs:897:8 flow_arg_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:903:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:915:8 CtxBoundImplSE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:917:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let fs: [fn(String, String) -> String; 1] = [ov_first];
        let r = fs[0](a, b);
        sink_string(r);
    }
}

pub fn flow_arg_string_impl_arg() {
    let _a = p("fixture.rs:929:8 flow_arg_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:935:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:947:8 CtxImplArgImplSE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:949:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let fs: [fn(String, String) -> String; 1] = [ov_first];
        let r = fs[0](a, b);
        sink_string(r);
    }
}

pub fn flow_arg_string_impl_ret() {
    let _a = p("fixture.rs:961:8 flow_arg_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:968:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:980:8 CtxMakeImplSE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:982:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let fs: [fn(String, String) -> String; 1] = [ov_first];
        let r = fs[0](a, b);
        sink_string(r);
    }
}

pub fn flow_arg_string_bound_dyn() {
    let _a = p("fixture.rs:994:8 flow_arg_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1000:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1012:8 CtxDynImplSE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:1014:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let fs: [fn(String, String) -> String; 1] = [ov_first];
        let r = fs[0](a, b);
        sink_string(r);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1026:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1032:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1044:8 CtxBoundImplSC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:1046:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let fs: [fn(String, String) -> String; 1] = [ov_first];
        let r = fs[0](a, b);
        sink_string(r);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1058:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1064:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1076:8 CtxImplArgImplSC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:1078:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let fs: [fn(String, String) -> String; 1] = [ov_first];
        let r = fs[0](a, b);
        sink_string(r);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1090:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1097:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1109:8 CtxMakeImplSC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:1111:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let fs: [fn(String, String) -> String; 1] = [ov_first];
        let r = fs[0](a, b);
        sink_string(r);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1123:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1129:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1141:8 CtxDynImplSC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:1143:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let fs: [fn(String, String) -> String; 1] = [ov_first];
        let r = fs[0](a, b);
        sink_string(r);
    }
}
