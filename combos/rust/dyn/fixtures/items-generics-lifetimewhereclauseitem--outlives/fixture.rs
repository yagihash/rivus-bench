use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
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
        sink(v);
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
        let _a = p("fixture.rs:42:8 CtxObjE::run");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:44:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        sink(v);
    }
}

pub fn flow_first_any_method() {
    let _a = p("fixture.rs:59:8 flow_first_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:70:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:73:34 closure");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:75:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        sink(v);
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
        let _a = p("fixture.rs:98:8 CtxObjC::run");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:100:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        sink(v);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:115:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_first_string_any_downcast() {
    let _a = p("fixture.rs:126:8 flow_first_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:129:35 closure");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:131:12 fl_pick");
            if c { x } else { y }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        sink_string(v);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjSE;

impl CtxObjSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:154:8 CtxObjSE::run");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:156:12 fl_pick");
            if c { x } else { y }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        sink_string(v);
    }
}

pub fn flow_first_string_any_method() {
    let _a = p("fixture.rs:171:8 flow_first_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:182:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:185:35 closure");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:187:12 fl_pick");
            if c { x } else { y }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        sink_string(v);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjSC;

impl CtxObjSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:210:8 CtxObjSC::run");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:212:12 fl_pick");
            if c { x } else { y }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        sink_string(v);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:227:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
