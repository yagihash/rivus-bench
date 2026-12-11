use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_mut_write_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_mut_write_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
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
        x
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:47:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:50:34 closure");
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
        x
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
