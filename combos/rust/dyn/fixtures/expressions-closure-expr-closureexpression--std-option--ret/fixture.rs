use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_map_arg_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_map_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:26:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:30:34 closure");
            20
        });
        r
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
        let _a = p("fixture.rs:47:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:56:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:60:34 closure");
            20
        });
        r
    }
}

pub fn flow_map_arg_any_method() {
    let _a = p("fixture.rs:68:8 flow_map_arg_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:80:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:83:34 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:92:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:96:34 closure");
            20
        });
        r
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
        let _a = p("fixture.rs:113:8 CtxObjC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:122:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:126:34 closure");
            20
        });
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:134:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
