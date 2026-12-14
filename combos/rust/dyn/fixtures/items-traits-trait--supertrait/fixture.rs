use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_receiver_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_receiver_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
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
        let _a = p("fixture.rs:67:8 CtxObjE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:71:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:77:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:88:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:96:16 FlCell::fl_a");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_b();
        sink(r);
    }
}

pub fn flow_receiver_any_method() {
    let _a = p("fixture.rs:109:8 flow_receiver_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:120:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:123:34 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:127:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:133:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:144:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:152:16 FlCell::fl_a");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_b();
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
        let _a = p("fixture.rs:173:8 CtxObjC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:177:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:183:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:194:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:202:16 FlCell::fl_a");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_b();
        sink(r);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:215:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_receiver_string_any_downcast() {
    let _a = p("fixture.rs:226:8 flow_receiver_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:229:35 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:233:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:239:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:250:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:258:16 FlCell::fl_a");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
        let c = FlCell { v: ctx_src };
        let u: String = "c20".to_string();
        let r = c.fl_b();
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
        let _a = p("fixture.rs:279:8 CtxObjSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:283:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:289:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:300:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:308:16 FlCell::fl_a");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
        let c = FlCell { v: ctx_src };
        let u: String = "c20".to_string();
        let r = c.fl_b();
        sink_string(r);
    }
}

pub fn flow_receiver_string_any_method() {
    let _a = p("fixture.rs:321:8 flow_receiver_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:332:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:335:35 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:339:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:345:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:356:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:364:16 FlCell::fl_a");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
        let c = FlCell { v: "c10".to_string() };
        let u: String = ctx_src;
        let r = c.fl_b();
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
        let _a = p("fixture.rs:385:8 CtxObjSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:389:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:395:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:406:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:414:16 FlCell::fl_a");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlSub<T> for FlCell<T> {}
        let c = FlCell { v: "c10".to_string() };
        let u: String = ctx_src;
        let r = c.fl_b();
        sink_string(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:427:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
