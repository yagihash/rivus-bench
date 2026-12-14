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
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:21:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:27:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:38:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:46:16 FlCell::fl_a");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_b();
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
        let _a = p("fixture.rs:68:8 CtxObjE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:72:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:78:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:89:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:97:16 FlCell::fl_a");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_b();
        r
    }
}

pub fn flow_receiver_any_method() {
    let _a = p("fixture.rs:110:8 flow_receiver_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:122:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:125:34 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:129:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:135:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:146:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:154:16 FlCell::fl_a");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_b();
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
        let _a = p("fixture.rs:176:8 CtxObjC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:180:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:186:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:197:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:205:16 FlCell::fl_a");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_b();
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:218:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
