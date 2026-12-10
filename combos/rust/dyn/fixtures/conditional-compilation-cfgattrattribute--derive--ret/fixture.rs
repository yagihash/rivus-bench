use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFni = Box<dyn Fn(i64) -> i64>;

pub fn flow_cfg_attr_derive_clone_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_cfg_attr_derive_clone_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:23:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: ctx_src }, b: Part { v: 20 } };
        let c = w.clone();
        let r: i64 = c.a.v;
        r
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
    let _a = p("fixture.rs:48:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:51:34 closure");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:57:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: 10 }, b: Part { v: ctx_src } };
        let c = w.clone();
        let r: i64 = c.a.v;
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
