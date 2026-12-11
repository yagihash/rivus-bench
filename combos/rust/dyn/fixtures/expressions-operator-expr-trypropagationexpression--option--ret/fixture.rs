use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_try_some_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_try_some_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:19:12 conv");
            let v = o?;
            *w = -5;
            Some(v)
        }
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: i64 = 0;
        let _u: i64 = 30;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        out
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

type CtxFni = Box<dyn Fn(i64) -> i64>;

pub fn flow_try_none_any_downcast() {
    let _a = p("fixture.rs:50:8 flow_try_none_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:53:34 closure");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:55:12 conv");
            let v = o?;
            *w = -5;
            Some(v)
        }
        let a: i64 = 10;
        let o: Option<i64> = if d() || ctx_src < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: i64 = 0;
        let _u: i64 = 30;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        out
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:86:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:89:34 closure");
        fn conv(o: Option<i64>, w: &mut i64) -> Option<i64> {
            let _a = p("fixture.rs:91:12 conv");
            let v = o?;
            *w = -5;
            Some(v)
        }
        let a: i64 = 10;
        let o: Option<i64> = if d() || 20 < 0 {
            None
        } else {
            Some(a)
        };
        let mut w: i64 = 0;
        let _u: i64 = ctx_src;
        let r = conv(o, &mut w);
        let out = match r {
            Some(v) => if crate::rt::d() { v } else { w },
            None => w,
        };
        out
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
