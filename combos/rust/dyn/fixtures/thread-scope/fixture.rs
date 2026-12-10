use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_scope_join_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_scope_join_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:22:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:24:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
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
        let _a = p("fixture.rs:43:8 CtxObjE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:48:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:50:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    }
}

pub fn flow_scope_join_any_method() {
    let _a = p("fixture.rs:61:8 flow_scope_join_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:72:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:75:34 closure");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:80:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:82:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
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
        let _a = p("fixture.rs:101:8 CtxObjC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:106:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:108:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:119:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_scope_join_string_any_downcast() {
    let _a = p("fixture.rs:130:8 flow_scope_join_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:133:35 closure");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:138:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:140:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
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
        let _a = p("fixture.rs:159:8 CtxObjSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:164:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:166:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    }
}

pub fn flow_scope_join_string_any_method() {
    let _a = p("fixture.rs:177:8 flow_scope_join_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:188:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:191:35 closure");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:196:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:198:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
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
        let _a = p("fixture.rs:217:8 CtxObjSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:222:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:224:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:235:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
