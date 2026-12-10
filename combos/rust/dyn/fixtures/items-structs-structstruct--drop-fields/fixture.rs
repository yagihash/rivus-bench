use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_field_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_field_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:21:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = 30;
        let x = FlD { v: 20 };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjI;

impl CtxObjI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:46:8 CtxObjI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:50:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = 30;
        let x = FlD { v: 20 };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn flow_field_first_any_method() {
    let _a = p("fixture.rs:67:8 flow_field_first_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:78:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:81:34 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:85:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 20 };
        let y = FlD { v: 10 };
        let pair = FlPair { b: x, a: y };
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
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:114:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 20 };
        let y = FlD { v: 10 };
        let pair = FlPair { b: x, a: y };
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

type CtxFnsi = Box<dyn Fn(String)>;

pub fn flow_field_first_string_any_downcast() {
    let _a = p("fixture.rs:142:8 flow_field_first_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsi = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:145:35 closure");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:149:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = "c30".to_string();
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsi>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjSI;

impl CtxObjSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:174:8 CtxObjSI::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:178:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = "c30".to_string();
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: ctx_src };
        let pair = FlPair { b: x, a: y };
    }
}

pub fn flow_field_first_string_any_method() {
    let _a = p("fixture.rs:195:8 flow_field_first_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSI);
    let ctx_d = ctx_a.downcast::<CtxObjSI>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:206:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:209:35 closure");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:213:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = ctx_src;
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: "c10".to_string() };
        let pair = FlPair { b: x, a: y };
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
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:242:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        struct FlPair {
            a: FlD,
            b: FlD,
        }
        let u: String = ctx_src;
        let x = FlD { v: "c20".to_string() };
        let y = FlD { v: "c10".to_string() };
        let pair = FlPair { b: x, a: y };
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
