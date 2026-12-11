use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_receiver_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_receiver_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:22:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:27:16 set");
                self.0 = v;
            }
        }
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let m = OvM(a);
        let r = &m;
        let rr = &r;
        let q = rr.add(b);
        sink(q);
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
        let _a = p("fixture.rs:51:8 CtxObjE::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:56:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:61:16 set");
                self.0 = v;
            }
        }
        let _k = 30;
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let m = OvM(a);
        let r = &m;
        let rr = &r;
        let q = rr.add(b);
        sink(q);
    }
}

pub fn flow_receiver_any_method() {
    let _a = p("fixture.rs:77:8 flow_receiver_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:88:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:91:34 closure");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:96:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:101:16 set");
                self.0 = v;
            }
        }
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let m = OvM(a);
        let r = &m;
        let rr = &r;
        let q = rr.add(b);
        sink(q);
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
        let _a = p("fixture.rs:125:8 CtxObjC::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:130:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:135:16 set");
                self.0 = v;
            }
        }
        let _k = ctx_src;
        let a: i64 = 10;
        let b: i64 = 20;
        let m = OvM(a);
        let r = &m;
        let rr = &r;
        let q = rr.add(b);
        sink(q);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:151:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_receiver_string_any_downcast() {
    let _a = p("fixture.rs:162:8 flow_receiver_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:165:35 closure");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:170:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:175:16 set");
                self.0 = v;
            }
        }
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = &m;
        let rr = &r;
        let q = rr.add(b);
        sink_string(q);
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
        let _a = p("fixture.rs:199:8 CtxObjSE::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:204:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:209:16 set");
                self.0 = v;
            }
        }
        let _k = "c30".to_string();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = &m;
        let rr = &r;
        let q = rr.add(b);
        sink_string(q);
    }
}

pub fn flow_receiver_string_any_method() {
    let _a = p("fixture.rs:225:8 flow_receiver_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:236:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:239:35 closure");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:244:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:249:16 set");
                self.0 = v;
            }
        }
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = &m;
        let rr = &r;
        let q = rr.add(b);
        sink_string(q);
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
        let _a = p("fixture.rs:273:8 CtxObjSC::run");
        struct OvM<T>(T);
        
        impl<T: Clone> OvM<T> {
            fn add(&self, v: T) -> T {
                let _a = p("fixture.rs:278:16 add");
                if crate::rt::d() { self.0.clone() } else { v }
            }
        
            fn set(&mut self, v: T) {
                let _a = p("fixture.rs:283:16 set");
                self.0 = v;
            }
        }
        let _k = ctx_src;
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let m = OvM(a);
        let r = &m;
        let rr = &r;
        let q = rr.add(b);
        sink_string(q);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:299:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
