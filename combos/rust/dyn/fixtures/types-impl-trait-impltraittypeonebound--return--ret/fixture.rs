use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_call_return_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_call_return_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:22:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:33:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:39:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let o = fl_make(a);
        let r = o.fl_n();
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
        let _a = p("fixture.rs:63:8 CtxObjE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:68:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:79:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:85:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let o = fl_make(a);
        let r = o.fl_n();
        r
    }
}

pub fn flow_call_return_any_method() {
    let _a = p("fixture.rs:100:8 flow_call_return_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:112:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:115:34 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:120:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:131:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:137:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = fl_make(a);
        let r = o.fl_n();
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
        let _a = p("fixture.rs:161:8 CtxObjC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:166:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:177:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:183:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        fn fl_make<T: Clone>(v: T) -> impl FlN<T> { FlDog { v } }
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = fl_make(a);
        let r = o.fl_n();
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:198:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
