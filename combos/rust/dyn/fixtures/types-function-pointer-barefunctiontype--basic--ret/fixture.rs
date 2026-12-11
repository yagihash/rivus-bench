use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_arg_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        trait FlStep {
            fn fl_up(self) -> Self;
            fn fl_down(self) -> Self;
        }
        impl FlStep for i64 {
            fn fl_up(self) -> i64 { self + 1 }
            fn fl_down(self) -> i64 { self - 1 }
        }
        impl FlStep for String {
            fn fl_up(mut self) -> String {
                let _a = p("fixture.rs:28:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:33:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:40:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:44:12 fl_dec");
            x.fl_down()
        }
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let f: fn(i64) -> i64 = if crate::rt::d() {
            fl_inc
        } else {
            fl_dec
        };
        let r = f(a);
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
        let _a = p("fixture.rs:69:8 CtxObjE::run");
        trait FlStep {
            fn fl_up(self) -> Self;
            fn fl_down(self) -> Self;
        }
        impl FlStep for i64 {
            fn fl_up(self) -> i64 { self + 1 }
            fn fl_down(self) -> i64 { self - 1 }
        }
        impl FlStep for String {
            fn fl_up(mut self) -> String {
                let _a = p("fixture.rs:80:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:85:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:92:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:96:12 fl_dec");
            x.fl_down()
        }
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let f: fn(i64) -> i64 = if crate::rt::d() {
            fl_inc
        } else {
            fl_dec
        };
        let r = f(a);
        r
    }
}

pub fn flow_arg_any_method() {
    let _a = p("fixture.rs:112:8 flow_arg_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:124:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:127:34 closure");
        trait FlStep {
            fn fl_up(self) -> Self;
            fn fl_down(self) -> Self;
        }
        impl FlStep for i64 {
            fn fl_up(self) -> i64 { self + 1 }
            fn fl_down(self) -> i64 { self - 1 }
        }
        impl FlStep for String {
            fn fl_up(mut self) -> String {
                let _a = p("fixture.rs:138:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:143:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:150:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:154:12 fl_dec");
            x.fl_down()
        }
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let f: fn(i64) -> i64 = if crate::rt::d() {
            fl_inc
        } else {
            fl_dec
        };
        let r = f(a);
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
        let _a = p("fixture.rs:179:8 CtxObjC::run");
        trait FlStep {
            fn fl_up(self) -> Self;
            fn fl_down(self) -> Self;
        }
        impl FlStep for i64 {
            fn fl_up(self) -> i64 { self + 1 }
            fn fl_down(self) -> i64 { self - 1 }
        }
        impl FlStep for String {
            fn fl_up(mut self) -> String {
                let _a = p("fixture.rs:190:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:195:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:202:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:206:12 fl_dec");
            x.fl_down()
        }
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let f: fn(i64) -> i64 = if crate::rt::d() {
            fl_inc
        } else {
            fl_dec
        };
        let r = f(a);
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:222:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
