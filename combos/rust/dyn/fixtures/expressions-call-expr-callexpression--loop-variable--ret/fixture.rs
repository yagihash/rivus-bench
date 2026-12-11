use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_arg_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:20:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:45:8 CtxObjE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:48:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    }
}

pub fn flow_arg_any_method() {
    let _a = p("fixture.rs:64:8 flow_arg_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:76:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:79:34 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:82:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:107:8 CtxObjC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:110:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:126:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
