use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_guard_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_guard_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let g: Option<i64> = if d() {
            Some(b)
        } else {
            None
        };
        let x: i64 = match o {
            Some(v) if let Some(w) = &g => v + w,
            Some(v) => v,
            None => 30,
        };
        let _u: i64 = 40;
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
        let _a = p("fixture.rs:49:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let g: Option<i64> = if d() {
            Some(b)
        } else {
            None
        };
        let x: i64 = match o {
            Some(v) if let Some(w) = &g => v + w,
            Some(v) => v,
            None => 30,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_guard_first_any_method() {
    let _a = p("fixture.rs:73:8 flow_guard_first_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:84:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:87:34 closure");
        let a: i64 = 10;
        let b: i64 = 20;
        let o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let g: Option<i64> = if d() {
            Some(b)
        } else {
            None
        };
        let x: i64 = match o {
            Some(v) if let Some(w) = &g => v + w,
            Some(v) => v,
            None => 30,
        };
        let _u: i64 = ctx_src;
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
        let _a = p("fixture.rs:119:8 CtxObjC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let g: Option<i64> = if d() {
            Some(b)
        } else {
            None
        };
        let x: i64 = match o {
            Some(v) if let Some(w) = &g => v + w,
            Some(v) => v,
            None => 30,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:143:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_guard_first_string_any_downcast() {
    let _a = p("fixture.rs:154:8 flow_guard_first_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:157:35 closure");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let o: Option<String> = if d() {
            Some(a)
        } else {
            None
        };
        let g: Option<String> = if d() {
            Some(b)
        } else {
            None
        };
        let x: String = match o {
            Some(v) if let Some(w) = &g => v + w,
            Some(v) => v,
            None => "c30".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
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
        let _a = p("fixture.rs:189:8 CtxObjSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let o: Option<String> = if d() {
            Some(a)
        } else {
            None
        };
        let g: Option<String> = if d() {
            Some(b)
        } else {
            None
        };
        let x: String = match o {
            Some(v) if let Some(w) = &g => v + w,
            Some(v) => v,
            None => "c30".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_guard_first_string_any_method() {
    let _a = p("fixture.rs:213:8 flow_guard_first_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:224:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:227:35 closure");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let o: Option<String> = if d() {
            Some(a)
        } else {
            None
        };
        let g: Option<String> = if d() {
            Some(b)
        } else {
            None
        };
        let x: String = match o {
            Some(v) if let Some(w) = &g => v + w,
            Some(v) => v,
            None => "c30".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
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
        let _a = p("fixture.rs:259:8 CtxObjSC::run");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let o: Option<String> = if d() {
            Some(a)
        } else {
            None
        };
        let g: Option<String> = if d() {
            Some(b)
        } else {
            None
        };
        let x: String = match o {
            Some(v) if let Some(w) = &g => v + w,
            Some(v) => v,
            None => "c30".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:283:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
