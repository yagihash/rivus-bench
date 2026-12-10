use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_receiver_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_receiver_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:22:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:30:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:38:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_twice();
        r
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
    let _a = p("fixture.rs:58:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:61:34 closure");
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:66:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlG<T: FlDbl> {
            fn fl_v(&self) -> T;
            fn fl_twice(&self) -> T {
                let _a = p("fixture.rs:74:16 FlG::fl_twice");
                let v = self.fl_v();
                v.fl_dbl()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone + FlDbl> FlG<T> for FlCell<T> {
            fn fl_v(&self) -> T {
                let _a = p("fixture.rs:82:16 FlCell::fl_v");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_twice();
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
