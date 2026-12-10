use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_mut_write_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_mut_write_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let b: i64 = 20;
        let mut o: Option<i64> = if d() {
            Some(b)
        } else {
            None
        };
        match o {
            Some(ref mut v) => {
                *v = ctx_src;
            }
            None => {}
        }
        let x: i64 = match o {
            Some(w) => w,
            None => 30,
        };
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
        let _a = p("fixture.rs:47:8 CtxObjE::run");
        let b: i64 = 20;
        let mut o: Option<i64> = if d() {
            Some(b)
        } else {
            None
        };
        match o {
            Some(ref mut v) => {
                *v = ctx_src;
            }
            None => {}
        }
        let x: i64 = match o {
            Some(w) => w,
            None => 30,
        };
        sink(x);
    }
}

pub fn flow_mut_write_any_method() {
    let _a = p("fixture.rs:69:8 flow_mut_write_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:80:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:83:34 closure");
        let b: i64 = ctx_src;
        let mut o: Option<i64> = if d() {
            Some(b)
        } else {
            None
        };
        match o {
            Some(ref mut v) => {
                *v = 10;
            }
            None => {}
        }
        let x: i64 = match o {
            Some(w) => w,
            None => 30,
        };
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
        let _a = p("fixture.rs:113:8 CtxObjC::run");
        let b: i64 = ctx_src;
        let mut o: Option<i64> = if d() {
            Some(b)
        } else {
            None
        };
        match o {
            Some(ref mut v) => {
                *v = 10;
            }
            None => {}
        }
        let x: i64 = match o {
            Some(w) => w,
            None => 30,
        };
        sink(x);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:135:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_mut_write_string_any_downcast() {
    let _a = p("fixture.rs:146:8 flow_mut_write_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:149:35 closure");
        let b: String = "c20".to_string();
        let mut o: Option<String> = if d() {
            Some(b)
        } else {
            None
        };
        match o {
            Some(ref mut v) => {
                *v = ctx_src;
            }
            None => {}
        }
        let x: String = match o {
            Some(w) => w,
            None => "c30".to_string(),
        };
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
        let _a = p("fixture.rs:179:8 CtxObjSE::run");
        let b: String = "c20".to_string();
        let mut o: Option<String> = if d() {
            Some(b)
        } else {
            None
        };
        match o {
            Some(ref mut v) => {
                *v = ctx_src;
            }
            None => {}
        }
        let x: String = match o {
            Some(w) => w,
            None => "c30".to_string(),
        };
        sink_string(x);
    }
}

pub fn flow_mut_write_string_any_method() {
    let _a = p("fixture.rs:201:8 flow_mut_write_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:212:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:215:35 closure");
        let b: String = ctx_src;
        let mut o: Option<String> = if d() {
            Some(b)
        } else {
            None
        };
        match o {
            Some(ref mut v) => {
                *v = "c10".to_string();
            }
            None => {}
        }
        let x: String = match o {
            Some(w) => w,
            None => "c30".to_string(),
        };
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
        let _a = p("fixture.rs:245:8 CtxObjSC::run");
        let b: String = ctx_src;
        let mut o: Option<String> = if d() {
            Some(b)
        } else {
            None
        };
        match o {
            Some(ref mut v) => {
                *v = "c10".to_string();
            }
            None => {}
        }
        let x: String = match o {
            Some(w) => w,
            None => "c30".to_string(),
        };
        sink_string(x);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:267:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
