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
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:22:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = ctx_src;
        let y: i64 = (20 & 7) + 1;
        let _k = 30;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        x ^ w.0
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
    let _a = p("fixture.rs:48:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:51:34 closure");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:56:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = 10;
        let y: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        x ^ w.0
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
