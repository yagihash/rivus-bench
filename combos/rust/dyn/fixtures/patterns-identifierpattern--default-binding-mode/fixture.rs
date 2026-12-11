use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_dbm_ref_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_dbm_ref_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let a: i64 = ctx_src;
        let mut o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let r: i64 = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => 0,
        };
        match &mut o {
            Some(v) => {
                *v = 20;
            }
            None => {}
        }
        let x: i64 = match o {
            Some(w) => w,
            None => 0,
        };
        let _u: i64 = 30;
        let z: i64 = r + &x;
        sink(z);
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
        let _a = p("fixture.rs:55:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let mut o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let r: i64 = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => 0,
        };
        match &mut o {
            Some(v) => {
                *v = 20;
            }
            None => {}
        }
        let x: i64 = match o {
            Some(w) => w,
            None => 0,
        };
        let _u: i64 = 30;
        let z: i64 = r + &x;
        sink(z);
    }
}

pub fn flow_dbm_ref_any_method() {
    let _a = p("fixture.rs:85:8 flow_dbm_ref_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:96:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:99:34 closure");
        let a: i64 = 10;
        let mut o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let r: i64 = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => 0,
        };
        match &mut o {
            Some(v) => {
                *v = 20;
            }
            None => {}
        }
        let x: i64 = match o {
            Some(w) => w,
            None => 0,
        };
        let _u: i64 = ctx_src;
        let z: i64 = r + &x;
        sink(z);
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
        let _a = p("fixture.rs:137:8 CtxObjC::run");
        let a: i64 = 10;
        let mut o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let r: i64 = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => 0,
        };
        match &mut o {
            Some(v) => {
                *v = 20;
            }
            None => {}
        }
        let x: i64 = match o {
            Some(w) => w,
            None => 0,
        };
        let _u: i64 = ctx_src;
        let z: i64 = r + &x;
        sink(z);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:167:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_dbm_ref_string_any_downcast() {
    let _a = p("fixture.rs:178:8 flow_dbm_ref_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:181:35 closure");
        let a: String = ctx_src;
        let mut o: Option<String> = if d() {
            Some(a)
        } else {
            None
        };
        let r: String = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => String::new(),
        };
        match &mut o {
            Some(v) => {
                *v = "c20".to_string();
            }
            None => {}
        }
        let x: String = match o {
            Some(w) => w,
            None => String::new(),
        };
        let _u: String = "c30".to_string();
        let z: String = r + &x;
        sink_string(z);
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
        let _a = p("fixture.rs:219:8 CtxObjSE::run");
        let a: String = ctx_src;
        let mut o: Option<String> = if d() {
            Some(a)
        } else {
            None
        };
        let r: String = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => String::new(),
        };
        match &mut o {
            Some(v) => {
                *v = "c20".to_string();
            }
            None => {}
        }
        let x: String = match o {
            Some(w) => w,
            None => String::new(),
        };
        let _u: String = "c30".to_string();
        let z: String = r + &x;
        sink_string(z);
    }
}

pub fn flow_dbm_ref_string_any_method() {
    let _a = p("fixture.rs:249:8 flow_dbm_ref_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:260:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:263:35 closure");
        let a: String = "c10".to_string();
        let mut o: Option<String> = if d() {
            Some(a)
        } else {
            None
        };
        let r: String = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => String::new(),
        };
        match &mut o {
            Some(v) => {
                *v = "c20".to_string();
            }
            None => {}
        }
        let x: String = match o {
            Some(w) => w,
            None => String::new(),
        };
        let _u: String = ctx_src;
        let z: String = r + &x;
        sink_string(z);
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
        let _a = p("fixture.rs:301:8 CtxObjSC::run");
        let a: String = "c10".to_string();
        let mut o: Option<String> = if d() {
            Some(a)
        } else {
            None
        };
        let r: String = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => String::new(),
        };
        match &mut o {
            Some(v) => {
                *v = "c20".to_string();
            }
            None => {}
        }
        let x: String = match o {
            Some(w) => w,
            None => String::new(),
        };
        let _u: String = ctx_src;
        let z: String = r + &x;
        sink_string(z);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:331:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
