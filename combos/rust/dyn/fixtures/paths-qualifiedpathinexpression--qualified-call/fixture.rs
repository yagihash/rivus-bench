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
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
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
        let _a = p("fixture.rs:60:8 CtxObjE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:65:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:76:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:82:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let u: i64 = 20;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        sink(r);
    }
}

pub fn flow_receiver_any_method() {
    let _a = p("fixture.rs:95:8 flow_receiver_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:106:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:109:34 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:114:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:125:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:131:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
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
        let _a = p("fixture.rs:152:8 CtxObjC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:157:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:168:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:174:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: 10 };
        let u: i64 = ctx_src;
        let r = <FlDog<i64> as FlN<i64>>::fl_n(&dog);
        sink(r);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:187:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_receiver_string_any_downcast() {
    let _a = p("fixture.rs:198:8 flow_receiver_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:201:35 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:206:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:217:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:223:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let u: String = "c20".to_string();
        let r = <FlDog<String> as FlN<String>>::fl_n(&dog);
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
        let _a = p("fixture.rs:244:8 CtxObjSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:249:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:260:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:266:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let u: String = "c20".to_string();
        let r = <FlDog<String> as FlN<String>>::fl_n(&dog);
        sink_string(r);
    }
}

pub fn flow_receiver_string_any_method() {
    let _a = p("fixture.rs:279:8 flow_receiver_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:290:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:293:35 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:298:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:309:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:315:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: "c10".to_string() };
        let u: String = ctx_src;
        let r = <FlDog<String> as FlN<String>>::fl_n(&dog);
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
        let _a = p("fixture.rs:336:8 CtxObjSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:341:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:352:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:358:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: "c10".to_string() };
        let u: String = ctx_src;
        let r = <FlDog<String> as FlN<String>>::fl_n(&dog);
        sink_string(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:371:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
