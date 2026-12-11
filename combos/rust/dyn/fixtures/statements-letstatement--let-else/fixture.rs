use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_else_matched_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_else_matched_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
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
        let _a = p("fixture.rs:43:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn flow_else_matched_any_method() {
    let _a = p("fixture.rs:61:8 flow_else_matched_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_else_diverge_any_downcast() {
    let _a = p("fixture.rs:72:8 flow_else_diverge_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:75:34 closure");
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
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
        let _a = p("fixture.rs:101:8 CtxObjI::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = 40;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn flow_else_diverge_any_method() {
    let _a = p("fixture.rs:119:8 flow_else_diverge_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:130:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:133:34 closure");
        let a: i64 = 10;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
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
        let _a = p("fixture.rs:159:8 CtxObjC::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: i64 = 20;
        let _u: i64 = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink(x);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:177:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_else_matched_string_any_downcast() {
    let _a = p("fixture.rs:188:8 flow_else_matched_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:191:35 closure");
        let a: String = ctx_src;
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = "c40".to_string();
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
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
        let _a = p("fixture.rs:217:8 CtxObjSE::run");
        let a: String = ctx_src;
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = "c40".to_string();
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink_string(x);
    }
}

pub fn flow_else_matched_string_any_method() {
    let _a = p("fixture.rs:235:8 flow_else_matched_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:246:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:249:35 closure");
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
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
        let _a = p("fixture.rs:275:8 CtxObjSC::run");
        let a: String = "c10".to_string();
        let o: Option<String> = if d() || 30 < 0 {
            None
        } else {
            Some(a)
        };
        let mut x: String = "c20".to_string();
        let _u: String = ctx_src;
        'b: {
            let Some(v) = o else { break 'b; };
            x = v;
        }
        sink_string(x);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:293:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
