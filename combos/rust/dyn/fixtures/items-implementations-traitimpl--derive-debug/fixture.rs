use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_debug_text_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_debug_text_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:24:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: ctx_src };
        let u: i64 = 20;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        sink(n);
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
        let _a = p("fixture.rs:46:8 CtxObjE::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:53:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: ctx_src };
        let u: i64 = 20;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        sink(n);
    }
}

pub fn flow_debug_text_any_method() {
    let _a = p("fixture.rs:67:8 flow_debug_text_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:78:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:81:34 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:88:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: 10 };
        let u: i64 = ctx_src;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        sink(n);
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
        let _a = p("fixture.rs:110:8 CtxObjC::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:117:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: 10 };
        let u: i64 = ctx_src;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        sink(n);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:131:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_debug_text_string_any_downcast() {
    let _a = p("fixture.rs:142:8 flow_debug_text_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:145:35 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:152:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: ctx_src };
        let u: String = "c20".to_string();
        let s = format!("{:?}", a);
        let n = <String as FlOut>::fl_out(s);
        sink_string(n);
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
        let _a = p("fixture.rs:174:8 CtxObjSE::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:181:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: ctx_src };
        let u: String = "c20".to_string();
        let s = format!("{:?}", a);
        let n = <String as FlOut>::fl_out(s);
        sink_string(n);
    }
}

pub fn flow_debug_text_string_any_method() {
    let _a = p("fixture.rs:195:8 flow_debug_text_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:206:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:209:35 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:216:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: "c10".to_string() };
        let u: String = ctx_src;
        let s = format!("{:?}", a);
        let n = <String as FlOut>::fl_out(s);
        sink_string(n);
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
        let _a = p("fixture.rs:238:8 CtxObjSC::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:245:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: "c10".to_string() };
        let u: String = ctx_src;
        let s = format!("{:?}", a);
        let n = <String as FlOut>::fl_out(s);
        sink_string(n);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:259:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
