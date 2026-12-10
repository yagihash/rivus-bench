use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_left_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_left_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        struct OvW(i64);
        
        impl std::ops::Div for OvW {
            type Output = OvW;
            fn div(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:23:16 div");
                OvW(self.0 / o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a / b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x / y;
        r ^ q.0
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
    let _a = p("fixture.rs:49:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:52:34 closure");
        struct OvW(i64);
        
        impl std::ops::Div for OvW {
            type Output = OvW;
            fn div(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:58:16 div");
                OvW(self.0 / o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a / b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x / y;
        r ^ q.0
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
