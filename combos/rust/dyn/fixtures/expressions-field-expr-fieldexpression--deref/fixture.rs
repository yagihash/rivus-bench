use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_read_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_read_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        
        struct OvW<T>(OvS<T>);
        
        impl<T> std::ops::Deref for OvW<T> {
            type Target = OvS<T>;
            fn deref(&self) -> &OvS<T> {
                let _a = p("fixture.rs:28:16 deref");
                &self.0
            }
        }
        let a = ctx_src;
        let b = 20;
        let s = OvS { f: a, g: b };
        let w = OvW(s);
        let r = w.f.clone();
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
    let _a = p("fixture.rs:49:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:52:34 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        
        struct OvW<T>(OvS<T>);
        
        impl<T> std::ops::Deref for OvW<T> {
            type Target = OvS<T>;
            fn deref(&self) -> &OvS<T> {
                let _a = p("fixture.rs:63:16 deref");
                &self.0
            }
        }
        let a = 10;
        let b = ctx_src;
        let s = OvS { f: a, g: b };
        let w = OvW(s);
        let r = w.f.clone();
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_read_string_any_downcast() {
    let _a = p("fixture.rs:84:8 flow_read_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:87:35 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        
        struct OvW<T>(OvS<T>);
        
        impl<T> std::ops::Deref for OvW<T> {
            type Target = OvS<T>;
            fn deref(&self) -> &OvS<T> {
                let _a = p("fixture.rs:98:16 deref");
                &self.0
            }
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let s = OvS { f: a, g: b };
        let w = OvW(s);
        let r = w.f.clone();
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
    let _a = p("fixture.rs:119:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:122:35 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        
        struct OvW<T>(OvS<T>);
        
        impl<T> std::ops::Deref for OvW<T> {
            type Target = OvS<T>;
            fn deref(&self) -> &OvS<T> {
                let _a = p("fixture.rs:133:16 deref");
                &self.0
            }
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let s = OvS { f: a, g: b };
        let w = OvW(s);
        let r = w.f.clone();
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
