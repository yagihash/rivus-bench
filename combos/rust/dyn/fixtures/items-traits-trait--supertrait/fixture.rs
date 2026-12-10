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
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:22:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:33:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:41:16 FlCell::fl_a");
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

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:61:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:64:34 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:69:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:80:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:88:16 FlCell::fl_a");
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

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_receiver_string_any_downcast() {
    let _a = p("fixture.rs:108:8 flow_receiver_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:111:35 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:116:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:127:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:135:16 FlCell::fl_a");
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

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:155:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:158:35 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:163:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlSup<T> {
            fn fl_a(&self) -> T;
        }
        trait FlSub<T: FlBump>: FlSup<T> {
            fn fl_b(&self) -> T {
                let _a = p("fixture.rs:174:16 FlSub::fl_b");
                let v = self.fl_a();
                v.fl_bump()
            }
        }
        struct FlCell<T> { v: T }
        impl<T: Clone> FlSup<T> for FlCell<T> {
            fn fl_a(&self) -> T {
                let _a = p("fixture.rs:182:16 FlCell::fl_a");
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
