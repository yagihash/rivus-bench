use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_operand_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_operand_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:23:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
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
    let _a = p("fixture.rs:46:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:49:34 closure");
        struct OvN(i64);
        
        impl std::ops::Neg for OvN {
            type Output = OvN;
            fn neg(self) -> OvN {
                let _a = p("fixture.rs:55:16 neg");
                OvN(-self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = -a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = -w;
        r ^ q.0
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
