use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_display_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_display_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        use std::fmt::Write;
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:21:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:29:16 fmt");
                let c = self.v.clone();
                rec(c);
                f.write_str("P")
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:37:16 fmt");
                let c = self.v.clone();
                rec(c);
                f.write_str("P")
            }
        }
        let x = P { v: ctx_src };
        let y = P { v: 20 };
        let z = P { v: 30 };
        let mut s = String::new();
        let r = write!(s, "{}", x);
        let q = write!(s, "{:?}", y);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:60:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:63:34 closure");
        use std::fmt::Write;
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:67:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:75:16 fmt");
                let c = self.v.clone();
                rec(c);
                f.write_str("P")
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:83:16 fmt");
                let c = self.v.clone();
                rec(c);
                f.write_str("P")
            }
        }
        let x = P { v: 10 };
        let y = P { v: 20 };
        let z = P { v: ctx_src };
        let mut s = String::new();
        let r = write!(s, "{}", x);
        let q = write!(s, "{:?}", y);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_display_string_any_downcast() {
    let _a = p("fixture.rs:106:8 flow_display_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:109:35 closure");
        use std::fmt::Write;
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:113:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:121:16 fmt");
                let c = self.v.clone();
                rec(c);
                f.write_str("P")
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:129:16 fmt");
                let c = self.v.clone();
                rec(c);
                f.write_str("P")
            }
        }
        let x = P { v: ctx_src };
        let y = P { v: "c20".to_string() };
        let z = P { v: "c30".to_string() };
        let mut s = String::new();
        let r = write!(s, "{}", x);
        let q = write!(s, "{:?}", y);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:152:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:155:35 closure");
        use std::fmt::Write;
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:159:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
        }
        impl fmt::Display for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:167:16 fmt");
                let c = self.v.clone();
                rec(c);
                f.write_str("P")
            }
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:175:16 fmt");
                let c = self.v.clone();
                rec(c);
                f.write_str("P")
            }
        }
        let x = P { v: "c10".to_string() };
        let y = P { v: "c20".to_string() };
        let z = P { v: ctx_src };
        let mut s = String::new();
        let r = write!(s, "{}", x);
        let q = write!(s, "{:?}", y);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
