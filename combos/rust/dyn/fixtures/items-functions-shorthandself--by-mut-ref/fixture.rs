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

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:57:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:60:34 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:64:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:70:16 acc");
                format!("{}{}", self, v)
            }
        }
        
        struct FlCell<T> { v: T }
        
        impl<T: Acc> FlCell<T> {
            fn fl_add(&mut self, n: T) {
                let _a = p("fixture.rs:79:16 FlCell::fl_add");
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

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_field_string_any_downcast() {
    let _a = p("fixture.rs:100:8 flow_field_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:103:35 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:107:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:113:16 acc");
                format!("{}{}", self, v)
            }
        }
        
        struct FlCell<T> { v: T }
        
        impl<T: Acc> FlCell<T> {
            fn fl_add(&mut self, n: T) {
                let _a = p("fixture.rs:122:16 FlCell::fl_add");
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

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:143:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:146:35 closure");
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
