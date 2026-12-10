use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_unwind_drop_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_unwind_drop_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:19:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:25:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = 20;
        let x = FlD { v: ctx_src };
        fl_diverge();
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
        let _a = p("fixture.rs:45:8 CtxObjI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:47:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:53:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = 20;
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn flow_unwind_drop_any_method() {
    let _a = p("fixture.rs:65:8 flow_unwind_drop_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:76:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:79:34 closure");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:81:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:87:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        fl_diverge();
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
        let _a = p("fixture.rs:107:8 CtxObjC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:109:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: i64 }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:115:16 drop");
                let v = self.v.clone();
                sink(v);
            }
        }
        let u: i64 = ctx_src;
        let x = FlD { v: 10 };
        fl_diverge();
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:127:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsi = Box<dyn Fn(String)>;

pub fn flow_unwind_drop_string_any_downcast() {
    let _a = p("fixture.rs:138:8 flow_unwind_drop_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsi = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:141:35 closure");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:143:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:149:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = "c20".to_string();
        let x = FlD { v: ctx_src };
        fl_diverge();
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
        let _a = p("fixture.rs:169:8 CtxObjSI::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:171:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:177:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = "c20".to_string();
        let x = FlD { v: ctx_src };
        fl_diverge();
    }
}

pub fn flow_unwind_drop_string_any_method() {
    let _a = p("fixture.rs:189:8 flow_unwind_drop_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSI);
    let ctx_d = ctx_a.downcast::<CtxObjSI>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:200:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:203:35 closure");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:205:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:211:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        fl_diverge();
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
        let _a = p("fixture.rs:231:8 CtxObjSC::run");
        fn fl_diverge() -> ! {
            let _a = p("fixture.rs:233:12 fl_diverge");
            panic!("fl_diverge");
        }
        struct FlD { v: String }
        impl Drop for FlD {
            fn drop(&mut self) {
                let _a = p("fixture.rs:239:16 drop");
                let v = self.v.clone();
                sink_string(v);
            }
        }
        let u: String = ctx_src;
        let x = FlD { v: "c10".to_string() };
        fl_diverge();
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:251:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
