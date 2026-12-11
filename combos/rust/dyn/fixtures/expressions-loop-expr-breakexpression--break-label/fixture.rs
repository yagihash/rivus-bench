use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_label_outer_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_label_outer_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = ctx_src;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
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
        let _a = p("fixture.rs:45:8 CtxObjE::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = ctx_src;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        sink(x);
    }
}

pub fn flow_label_outer_any_method() {
    let _a = p("fixture.rs:65:8 flow_label_outer_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_label_cond_any_downcast() {
    let _a = p("fixture.rs:76:8 flow_label_cond_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:79:34 closure");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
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
        let _a = p("fixture.rs:107:8 CtxObjI::run");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        sink(x);
    }
}

pub fn flow_label_cond_any_method() {
    let _a = p("fixture.rs:127:8 flow_label_cond_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:138:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:141:34 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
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
        let _a = p("fixture.rs:169:8 CtxObjC::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        sink(x);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:189:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_label_outer_string_any_downcast() {
    let _a = p("fixture.rs:200:8 flow_label_outer_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:203:35 closure");
        let k: bool = d() || 30 < 0;
        let _u: String = "c40".to_string();
        let mut x: String;
        'outer: loop {
            loop {
                x = ctx_src;
                if k {
                    break 'outer;
                }
                break;
            }
            x = "c20".to_string();
            break;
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
        let _a = p("fixture.rs:231:8 CtxObjSE::run");
        let k: bool = d() || 30 < 0;
        let _u: String = "c40".to_string();
        let mut x: String;
        'outer: loop {
            loop {
                x = ctx_src;
                if k {
                    break 'outer;
                }
                break;
            }
            x = "c20".to_string();
            break;
        }
        sink_string(x);
    }
}

pub fn flow_label_outer_string_any_method() {
    let _a = p("fixture.rs:251:8 flow_label_outer_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:262:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:265:35 closure");
        let k: bool = d() || 30 < 0;
        let _u: String = ctx_src;
        let mut x: String;
        'outer: loop {
            loop {
                x = "c10".to_string();
                if k {
                    break 'outer;
                }
                break;
            }
            x = "c20".to_string();
            break;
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
        let _a = p("fixture.rs:293:8 CtxObjSC::run");
        let k: bool = d() || 30 < 0;
        let _u: String = ctx_src;
        let mut x: String;
        'outer: loop {
            loop {
                x = "c10".to_string();
                if k {
                    break 'outer;
                }
                break;
            }
            x = "c20".to_string();
            break;
        }
        sink_string(x);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:313:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
