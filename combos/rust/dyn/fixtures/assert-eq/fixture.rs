use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_eq_left_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_eq_left_any_downcast");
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
            d: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:29:16 fmt");
                let s = self.d.to_string();
                let c = self.d.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl PartialEq for P {
            fn eq(&self, o: &P) -> bool {
                let _a = p("fixture.rs:38:16 eq");
                let c = self.v.clone();
                rec(c);
                let c2 = o.v.clone();
                rec(c2);
                self.v == o.v
            }
        }
        let dz = i64::default();
        let dw = i64::default();
        let a: i64 = ctx_src;
        let c: i64 = 30;
        let x = P { v: a, d: c };
        let y = P { v: 20, d: dz };
        let z = P { v: 40, d: dw };
        assert_eq!(x, y);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:65:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:68:34 closure");
        use std::fmt;
        fn rec(v: i64) {
            let _a = p("fixture.rs:71:12 rec");
            sink(v);
        }
        struct P {
            v: i64,
            d: i64,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:80:16 fmt");
                let s = self.d.to_string();
                let c = self.d.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl PartialEq for P {
            fn eq(&self, o: &P) -> bool {
                let _a = p("fixture.rs:89:16 eq");
                let c = self.v.clone();
                rec(c);
                let c2 = o.v.clone();
                rec(c2);
                self.v == o.v
            }
        }
        let dz = i64::default();
        let dw = i64::default();
        let a: i64 = 10;
        let c: i64 = 30;
        let x = P { v: a, d: c };
        let y = P { v: 20, d: dz };
        let z = P { v: ctx_src, d: dw };
        assert_eq!(x, y);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_eq_left_string_any_downcast() {
    let _a = p("fixture.rs:116:8 flow_eq_left_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:119:35 closure");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:122:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            d: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:131:16 fmt");
                let s = self.d.to_string();
                let c = self.d.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl PartialEq for P {
            fn eq(&self, o: &P) -> bool {
                let _a = p("fixture.rs:140:16 eq");
                let c = self.v.clone();
                rec(c);
                let c2 = o.v.clone();
                rec(c2);
                self.v == o.v
            }
        }
        let dz = String::default();
        let dw = String::default();
        let a: String = ctx_src;
        let c: String = "c30".to_string();
        let x = P { v: a, d: c };
        let y = P { v: "c20".to_string(), d: dz };
        let z = P { v: "c40".to_string(), d: dw };
        assert_eq!(x, y);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:167:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:170:35 closure");
        use std::fmt;
        fn rec(v: String) {
            let _a = p("fixture.rs:173:12 rec");
            sink_string(v);
        }
        struct P {
            v: String,
            d: String,
        }
        impl fmt::Debug for P {
            fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
                let _a = p("fixture.rs:182:16 fmt");
                let s = self.d.to_string();
                let c = self.d.clone();
                rec(c);
                f.write_str(&s)
            }
        }
        impl PartialEq for P {
            fn eq(&self, o: &P) -> bool {
                let _a = p("fixture.rs:191:16 eq");
                let c = self.v.clone();
                rec(c);
                let c2 = o.v.clone();
                rec(c2);
                self.v == o.v
            }
        }
        let dz = String::default();
        let dw = String::default();
        let a: String = "c10".to_string();
        let c: String = "c30".to_string();
        let x = P { v: a, d: c };
        let y = P { v: "c20".to_string(), d: dz };
        let z = P { v: ctx_src, d: dw };
        assert_eq!(x, y);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
