use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_chain_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_chain_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let o1: Option<i64> = if d() {
            Some(ctx_src)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = 40;
        if let Some(a) = o1 && let Some(b) = o2 {
            x = a + &b;
        }
        sink(x);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:46:8 CtxObjE::run");
        let o1: Option<i64> = if d() {
            Some(ctx_src)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = 40;
        if let Some(a) = o1 && let Some(b) = o2 {
            x = a + &b;
        }
        sink(x);
    }
}

pub fn flow_chain_first_any_method() {
    let _a = p("fixture.rs:67:8 flow_chain_first_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:78:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:81:34 closure");
        let o1: Option<i64> = if d() {
            Some(10)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = ctx_src;
        if let Some(a) = o1 && let Some(b) = o2 {
            x = a + &b;
        }
        sink(x);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:110:8 CtxObjC::run");
        let o1: Option<i64> = if d() {
            Some(10)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(20)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = ctx_src;
        if let Some(a) = o1 && let Some(b) = o2 {
            x = a + &b;
        }
        sink(x);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:131:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
