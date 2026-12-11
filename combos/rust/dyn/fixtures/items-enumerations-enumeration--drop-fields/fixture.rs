use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_payload_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_payload_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:21:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = 30;
        let x = FlD { v: ctx_src };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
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
        let _a = p("fixture.rs:50:8 CtxObjI::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:54:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = 30;
        let x = FlD { v: ctx_src };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn flow_payload_first_any_method() {
    let _a = p("fixture.rs:75:8 flow_payload_first_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:86:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:89:34 closure");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:93:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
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
        let _a = p("fixture.rs:122:8 CtxObjC::run");
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:126:16 drop");
                sink(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        let y = FlD { v: 20 };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:147:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsi = Box<dyn Fn(String)>;

pub fn flow_payload_first_string_any_downcast() {
    let _a = p("fixture.rs:158:8 flow_payload_first_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsi = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:161:35 closure");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:165:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = "c30".to_string();
        let x = FlD { v: ctx_src };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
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
        let _a = p("fixture.rs:194:8 CtxObjSI::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:198:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = "c30".to_string();
        let x = FlD { v: ctx_src };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn flow_payload_first_string_any_method() {
    let _a = p("fixture.rs:219:8 flow_payload_first_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSI);
    let ctx_d = ctx_a.downcast::<CtxObjSI>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:230:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:233:35 closure");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:237:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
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
        let _a = p("fixture.rs:266:8 CtxObjSC::run");
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:270:16 drop");
                sink_string(self.v.clone());
            }
        }
        enum FlE {
            One(FlD),
            Two(FlD, FlD),
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        let y = FlD { v: "c20".to_string() };
        let e = if crate::rt::d() {
            std::mem::forget(y);
            FlE::One(x)
        } else {
            FlE::Two(x, y)
        };
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:291:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
