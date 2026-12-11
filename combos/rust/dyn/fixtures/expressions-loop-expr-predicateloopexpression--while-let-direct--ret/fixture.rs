use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_let_payload_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_let_payload_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        x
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
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(ctx_src)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        x
    }
}

pub fn flow_let_payload_any_method() {
    let _a = p("fixture.rs:60:8 flow_let_payload_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFni = Box<dyn Fn(i64) -> i64>;

pub fn flow_let_tag_any_downcast() {
    let _a = p("fixture.rs:72:8 flow_let_tag_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:75:34 closure");
        let mut o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        x
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjI;

impl CtxObjI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:101:8 CtxObjI::run");
        let mut o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        x
    }
}

pub fn flow_let_tag_any_method() {
    let _a = p("fixture.rs:118:8 flow_let_tag_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:130:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:133:34 closure");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        x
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
        let _a = p("fixture.rs:159:8 CtxObjC::run");
        let mut o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(10)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        while let Some(v) = o {
            x = v;
            o = None;
        }
        x
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:176:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
