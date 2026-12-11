use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_new_sum_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_new_sum_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:21:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:27:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:36:16 FlCell::fl_sum");
                let _k = Self::K;
                self.v.acc(&self.v)
            }
        }
        let a: i64 = ctx_src;
        let c = FlCell::fl_new(a);
        let u: i64 = 20;
        let r = c.fl_sum();
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:59:8 CtxObjE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:63:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:69:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:78:16 FlCell::fl_sum");
                let _k = Self::K;
                self.v.acc(&self.v)
            }
        }
        let a: i64 = ctx_src;
        let c = FlCell::fl_new(a);
        let u: i64 = 20;
        let r = c.fl_sum();
        r
    }
}

pub fn flow_new_sum_any_method() {
    let _a = p("fixture.rs:92:8 flow_new_sum_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:104:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:107:34 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:111:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:117:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:126:16 FlCell::fl_sum");
                let _k = Self::K;
                self.v.acc(&self.v)
            }
        }
        let a: i64 = 10;
        let c = FlCell::fl_new(a);
        let u: i64 = ctx_src;
        let r = c.fl_sum();
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:149:8 CtxObjC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:153:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:159:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Acc> FlCell<T> {
            const K: i64 = 3;
            fn fl_new(v: T) -> FlCell<T> { FlCell { v } }
            fn fl_sum(&self) -> T {
                let _a = p("fixture.rs:168:16 FlCell::fl_sum");
                let _k = Self::K;
                self.v.acc(&self.v)
            }
        }
        let a: i64 = 10;
        let c = FlCell::fl_new(a);
        let u: i64 = ctx_src;
        let r = c.fl_sum();
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:182:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
