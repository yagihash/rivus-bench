use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:14:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:25:8 flow_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:31:8 flow_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:37:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:40:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
}

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:51:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:54:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:56:12 ov_first");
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
        let _a = p("fixture.rs:76:8 CtxImplE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:78:12 ov_first");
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
    let _a = p("fixture.rs:90:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:101:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:107:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:118:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:123:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:134:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:139:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:145:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:156:8 ctx_call_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:158:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:169:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:175:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:181:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:184:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:195:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:198:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:200:12 ov_first");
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
        let _a = p("fixture.rs:220:8 CtxImplC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:222:12 ov_first");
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
    let _a = p("fixture.rs:234:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:245:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:251:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:262:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:267:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:278:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:283:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:289:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let f: fn(i64, i64) -> i64 = ov_first;
    let r = f(a, b);
    sink(r);
}
