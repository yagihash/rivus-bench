use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_dbg_return_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_dbg_return_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:20:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:29:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: 30, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:54:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:57:34 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:60:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            tag: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:69:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = i64::default();
        let a: i64 = 10;
        let b: i64 = 20;
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_dbg_return_string_any_downcast() {
    let _a = p("fixture.rs:94:8 flow_dbg_return_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:97:35 closure");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:100:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:109:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: "c30".to_string(), tag: dz };
        let y = dbg!(x);
        rec(y.v);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:134:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:137:35 closure");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:140:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            tag: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:149:16 fmt");
                let s = self.tag.to_string();
                let c = self.tag.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        let dz = String::default();
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let x = P { v: a, tag: b };
        let z = P { v: ctx_src, tag: dz };
        let y = dbg!(x);
        rec(y.v);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
