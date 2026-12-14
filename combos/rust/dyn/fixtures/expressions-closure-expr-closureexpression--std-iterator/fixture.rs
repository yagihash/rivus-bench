use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_item_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_item_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        let i1: i64 = ctx_src;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:24:30 closure");
            10 < 25 && format!("{x}").len() % 4 != 1
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:28:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:33:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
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
        let i1: i64 = ctx_src;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:56:30 closure");
            10 < 25 && format!("{x}").len() % 4 != 1
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:60:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:65:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    }
}

pub fn flow_item_first_any_method() {
    let _a = p("fixture.rs:73:8 flow_item_first_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_filter_threshold_any_downcast() {
    let _a = p("fixture.rs:84:8 flow_filter_threshold_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:87:34 closure");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:94:30 closure");
            ctx_src < 25 && format!("{x}").len() % 4 != 1
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:98:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:103:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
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
        let _a = p("fixture.rs:119:8 CtxObjI::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:126:30 closure");
            ctx_src < 25 && format!("{x}").len() % 4 != 1
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:130:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:135:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    }
}

pub fn flow_filter_threshold_any_method() {
    let _a = p("fixture.rs:143:8 flow_filter_threshold_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjI);
    let ctx_d = ctx_a.downcast::<CtxObjI>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:154:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:157:34 closure");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:164:30 closure");
            10 < 25 && format!("{x}").len() % 4 != 1
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:168:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:173:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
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
        let _a = p("fixture.rs:189:8 CtxObjC::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:196:30 closure");
            10 < 25 && format!("{x}").len() % 4 != 1
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:200:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:205:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:213:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_item_first_string_any_downcast() {
    let _a = p("fixture.rs:224:8 flow_item_first_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:227:35 closure");
        let i1: String = ctx_src;
        let i2: String = "c30".to_string();
        let items: [String; 2] = [i1, i2];
        let u: String = "c40".to_string();
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:234:30 closure");
            10 < 25 && format!("{x}").len() % 4 != 1
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:238:31 closure");
            x.clone()
        });
        let z: String = String::new();
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:243:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink_string(total);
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
        let _a = p("fixture.rs:259:8 CtxObjSE::run");
        let i1: String = ctx_src;
        let i2: String = "c30".to_string();
        let items: [String; 2] = [i1, i2];
        let u: String = "c40".to_string();
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:266:30 closure");
            10 < 25 && format!("{x}").len() % 4 != 1
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:270:31 closure");
            x.clone()
        });
        let z: String = String::new();
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:275:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink_string(total);
    }
}

pub fn flow_item_first_string_any_method() {
    let _a = p("fixture.rs:283:8 flow_item_first_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:294:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:297:35 closure");
        let i1: String = "c20".to_string();
        let i2: String = "c30".to_string();
        let items: [String; 2] = [i1, i2];
        let u: String = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:304:30 closure");
            10 < 25 && format!("{x}").len() % 4 != 1
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:308:31 closure");
            x.clone()
        });
        let z: String = String::new();
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:313:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink_string(total);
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
        let _a = p("fixture.rs:329:8 CtxObjSC::run");
        let i1: String = "c20".to_string();
        let i2: String = "c30".to_string();
        let items: [String; 2] = [i1, i2];
        let u: String = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:336:30 closure");
            10 < 25 && format!("{x}").len() % 4 != 1
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:340:31 closure");
            x.clone()
        });
        let z: String = String::new();
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:345:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink_string(total);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:353:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
