use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_arg_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_arg_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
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
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:68:8 CtxObjE::run");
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
                let _a = p("fixture.rs:79:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:84:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:91:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:95:12 fl_dec");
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
        sink(r);
    }
}

pub fn flow_arg_any_method() {
    let _a = p("fixture.rs:111:8 flow_arg_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:122:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:125:34 closure");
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
                let _a = p("fixture.rs:136:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:141:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:148:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:152:12 fl_dec");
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
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:176:8 CtxObjC::run");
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
                let _a = p("fixture.rs:187:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:192:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:199:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:203:12 fl_dec");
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
        sink(r);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:219:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_arg_string_any_downcast() {
    let _a = p("fixture.rs:230:8 flow_arg_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:233:35 closure");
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
                let _a = p("fixture.rs:244:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:249:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:256:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:260:12 fl_dec");
            x.fl_down()
        }
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let f: fn(String) -> String = if crate::rt::d() {
            fl_inc
        } else {
            fl_dec
        };
        let r = f(a);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjSE;

impl CtxObjSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:284:8 CtxObjSE::run");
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
                let _a = p("fixture.rs:295:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:300:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:307:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:311:12 fl_dec");
            x.fl_down()
        }
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let f: fn(String) -> String = if crate::rt::d() {
            fl_inc
        } else {
            fl_dec
        };
        let r = f(a);
        sink_string(r);
    }
}

pub fn flow_arg_string_any_method() {
    let _a = p("fixture.rs:327:8 flow_arg_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:338:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:341:35 closure");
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
                let _a = p("fixture.rs:352:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:357:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:364:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:368:12 fl_dec");
            x.fl_down()
        }
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let f: fn(String) -> String = if crate::rt::d() {
            fl_inc
        } else {
            fl_dec
        };
        let r = f(a);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjSC;

impl CtxObjSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:392:8 CtxObjSC::run");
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
                let _a = p("fixture.rs:403:16 FlStep::fl_up");
                self.push('1');
                self
            }
            fn fl_down(mut self) -> String {
                let _a = p("fixture.rs:408:16 FlStep::fl_down");
                self.push('2');
                self
            }
        }
        
        fn fl_inc<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:415:12 fl_inc");
            x.fl_up()
        }
        fn fl_dec<T: FlStep>(x: T) -> T {
            let _a = p("fixture.rs:419:12 fl_dec");
            x.fl_down()
        }
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let f: fn(String) -> String = if crate::rt::d() {
            fl_inc
        } else {
            fl_dec
        };
        let r = f(a);
        sink_string(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:435:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
