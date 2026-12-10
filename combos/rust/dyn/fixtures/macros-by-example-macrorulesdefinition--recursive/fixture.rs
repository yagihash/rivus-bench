use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_recur_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_recur_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        macro_rules! sum {
            ($n:expr) => { $n };
            ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let z: i64 = 30;
        let u: i64 = 40;
        let other = sum!(u);
        let r = sum!(x, y, z);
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
        let _a = p("fixture.rs:41:8 CtxObjE::run");
        macro_rules! sum {
            ($n:expr) => { $n };
            ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let z: i64 = 30;
        let u: i64 = 40;
        let other = sum!(u);
        let r = sum!(x, y, z);
        sink(r);
    }
}

pub fn flow_recur_first_any_method() {
    let _a = p("fixture.rs:57:8 flow_recur_first_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:68:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:71:34 closure");
        macro_rules! sum {
            ($n:expr) => { $n };
            ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
        }
        let x: i64 = 10;
        let y: i64 = 20;
        let z: i64 = 30;
        let u: i64 = ctx_src;
        let other = sum!(u);
        let r = sum!(x, y, z);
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
        let _a = p("fixture.rs:95:8 CtxObjC::run");
        macro_rules! sum {
            ($n:expr) => { $n };
            ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
        }
        let x: i64 = 10;
        let y: i64 = 20;
        let z: i64 = 30;
        let u: i64 = ctx_src;
        let other = sum!(u);
        let r = sum!(x, y, z);
        sink(r);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:111:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_recur_first_string_any_downcast() {
    let _a = p("fixture.rs:122:8 flow_recur_first_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:125:35 closure");
        macro_rules! sum {
            ($n:expr) => { $n };
            ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
        }
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let z: String = "c30".to_string();
        let u: String = "c40".to_string();
        let other = sum!(u);
        let r = sum!(x, y, z);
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
        let _a = p("fixture.rs:149:8 CtxObjSE::run");
        macro_rules! sum {
            ($n:expr) => { $n };
            ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
        }
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let z: String = "c30".to_string();
        let u: String = "c40".to_string();
        let other = sum!(u);
        let r = sum!(x, y, z);
        sink_string(r);
    }
}

pub fn flow_recur_first_string_any_method() {
    let _a = p("fixture.rs:165:8 flow_recur_first_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:176:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:179:35 closure");
        macro_rules! sum {
            ($n:expr) => { $n };
            ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
        }
        let x: String = "c10".to_string();
        let y: String = "c20".to_string();
        let z: String = "c30".to_string();
        let u: String = ctx_src;
        let other = sum!(u);
        let r = sum!(x, y, z);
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
        let _a = p("fixture.rs:203:8 CtxObjSC::run");
        macro_rules! sum {
            ($n:expr) => { $n };
            ($n:expr, $($rest:expr),+) => { $n + &sum!($($rest),+) };
        }
        let x: String = "c10".to_string();
        let y: String = "c20".to_string();
        let z: String = "c30".to_string();
        let u: String = ctx_src;
        let other = sum!(u);
        let r = sum!(x, y, z);
        sink_string(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:219:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
