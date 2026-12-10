use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:19:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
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
        let _a = p("fixture.rs:43:8 CtxObjE::run");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:45:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
    }
}

pub fn flow_first_any_method() {
    let _a = p("fixture.rs:60:8 flow_first_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:72:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:75:34 closure");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:77:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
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
        let _a = p("fixture.rs:101:8 CtxObjC::run");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:103:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:118:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
