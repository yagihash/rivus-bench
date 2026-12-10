use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_map_arg_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_map_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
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
        sink(r);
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
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:55:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:59:34 closure");
            20
        });
        sink(r);
    }
}

pub fn flow_map_arg_any_method() {
    let _a = p("fixture.rs:67:8 flow_map_arg_any_method");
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
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:90:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:94:34 closure");
            20
        });
        sink(r);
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
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:119:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:123:34 closure");
            20
        });
        sink(r);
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

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_map_arg_string_any_downcast() {
    let _a = p("fixture.rs:142:8 flow_map_arg_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:145:35 closure");
        let a: String = ctx_src;
        let u: String = "c30".to_string();
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:154:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:158:34 closure");
            "c20".to_string()
        });
        sink_string(r);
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
        let _a = p("fixture.rs:174:8 CtxObjSE::run");
        let a: String = ctx_src;
        let u: String = "c30".to_string();
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:183:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:187:34 closure");
            "c20".to_string()
        });
        sink_string(r);
    }
}

pub fn flow_map_arg_string_any_method() {
    let _a = p("fixture.rs:195:8 flow_map_arg_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:206:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:209:35 closure");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:218:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:222:34 closure");
            "c20".to_string()
        });
        sink_string(r);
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
        let _a = p("fixture.rs:238:8 CtxObjSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:247:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:251:34 closure");
            "c20".to_string()
        });
        sink_string(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:259:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
