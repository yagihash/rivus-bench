use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_field_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_field_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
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
            fn fl_add(&mut self, n: T) {
                let _a = p("fixture.rs:36:16 FlCell::fl_add");
                let o = std::mem::take(&mut self.v);
                self.v = o.acc(&n);
            }
        }
        let mut c = FlCell { v: ctx_src };
        let n: i64 = 20;
        let u: i64 = 30;
        c.fl_add(n);
        sink(c.v.clone());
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
        let _a = p("fixture.rs:58:8 CtxObjE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:62:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:68:16 acc");
                format!("{}{}", self, v)
            }
        }
        
        struct FlCell<T> { v: T }
        
        impl<T: Acc> FlCell<T> {
            fn fl_add(&mut self, n: T) {
                let _a = p("fixture.rs:77:16 FlCell::fl_add");
                let o = std::mem::take(&mut self.v);
                self.v = o.acc(&n);
            }
        }
        let mut c = FlCell { v: ctx_src };
        let n: i64 = 20;
        let u: i64 = 30;
        c.fl_add(n);
        sink(c.v.clone());
    }
}

pub fn flow_field_any_method() {
    let _a = p("fixture.rs:91:8 flow_field_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:102:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:105:34 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:109:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:115:16 acc");
                format!("{}{}", self, v)
            }
        }
        
        struct FlCell<T> { v: T }
        
        impl<T: Acc> FlCell<T> {
            fn fl_add(&mut self, n: T) {
                let _a = p("fixture.rs:124:16 FlCell::fl_add");
                let o = std::mem::take(&mut self.v);
                self.v = o.acc(&n);
            }
        }
        let mut c = FlCell { v: 10 };
        let n: i64 = 20;
        let u: i64 = ctx_src;
        c.fl_add(n);
        sink(c.v.clone());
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
        let _a = p("fixture.rs:146:8 CtxObjC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:150:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:156:16 acc");
                format!("{}{}", self, v)
            }
        }
        
        struct FlCell<T> { v: T }
        
        impl<T: Acc> FlCell<T> {
            fn fl_add(&mut self, n: T) {
                let _a = p("fixture.rs:165:16 FlCell::fl_add");
                let o = std::mem::take(&mut self.v);
                self.v = o.acc(&n);
            }
        }
        let mut c = FlCell { v: 10 };
        let n: i64 = 20;
        let u: i64 = ctx_src;
        c.fl_add(n);
        sink(c.v.clone());
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:179:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_field_string_any_downcast() {
    let _a = p("fixture.rs:190:8 flow_field_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:193:35 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:197:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:203:16 acc");
                format!("{}{}", self, v)
            }
        }
        
        struct FlCell<T> { v: T }
        
        impl<T: Acc> FlCell<T> {
            fn fl_add(&mut self, n: T) {
                let _a = p("fixture.rs:212:16 FlCell::fl_add");
                let o = std::mem::take(&mut self.v);
                self.v = o.acc(&n);
            }
        }
        let mut c = FlCell { v: ctx_src };
        let n: String = "c20".to_string();
        let u: String = "c30".to_string();
        c.fl_add(n);
        sink_string(c.v.clone());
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
        let _a = p("fixture.rs:234:8 CtxObjSE::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:238:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:244:16 acc");
                format!("{}{}", self, v)
            }
        }
        
        struct FlCell<T> { v: T }
        
        impl<T: Acc> FlCell<T> {
            fn fl_add(&mut self, n: T) {
                let _a = p("fixture.rs:253:16 FlCell::fl_add");
                let o = std::mem::take(&mut self.v);
                self.v = o.acc(&n);
            }
        }
        let mut c = FlCell { v: ctx_src };
        let n: String = "c20".to_string();
        let u: String = "c30".to_string();
        c.fl_add(n);
        sink_string(c.v.clone());
    }
}

pub fn flow_field_string_any_method() {
    let _a = p("fixture.rs:267:8 flow_field_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:278:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:281:35 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:285:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:291:16 acc");
                format!("{}{}", self, v)
            }
        }
        
        struct FlCell<T> { v: T }
        
        impl<T: Acc> FlCell<T> {
            fn fl_add(&mut self, n: T) {
                let _a = p("fixture.rs:300:16 FlCell::fl_add");
                let o = std::mem::take(&mut self.v);
                self.v = o.acc(&n);
            }
        }
        let mut c = FlCell { v: "c10".to_string() };
        let n: String = "c20".to_string();
        let u: String = ctx_src;
        c.fl_add(n);
        sink_string(c.v.clone());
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
        let _a = p("fixture.rs:322:8 CtxObjSC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:326:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:332:16 acc");
                format!("{}{}", self, v)
            }
        }
        
        struct FlCell<T> { v: T }
        
        impl<T: Acc> FlCell<T> {
            fn fl_add(&mut self, n: T) {
                let _a = p("fixture.rs:341:16 FlCell::fl_add");
                let o = std::mem::take(&mut self.v);
                self.v = o.acc(&n);
            }
        }
        let mut c = FlCell { v: "c10".to_string() };
        let n: String = "c20".to_string();
        let u: String = ctx_src;
        c.fl_add(n);
        sink_string(c.v.clone());
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:355:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
