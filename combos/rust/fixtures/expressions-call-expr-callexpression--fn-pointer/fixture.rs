use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:17:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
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
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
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
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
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
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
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
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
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
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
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
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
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
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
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
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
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
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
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
        let f: fn(i64, i64) -> i64 = ov_first;
        let r = f(a, b);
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
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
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
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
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
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
}
