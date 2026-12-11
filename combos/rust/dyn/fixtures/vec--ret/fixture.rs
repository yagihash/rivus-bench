use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_vec_clone_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_vec_clone_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:23:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: 20 };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        c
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
    let _a = p("fixture.rs:44:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:47:34 closure");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:53:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: 10 };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        c
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
