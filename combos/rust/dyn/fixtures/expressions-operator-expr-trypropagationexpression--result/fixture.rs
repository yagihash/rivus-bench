use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_try_ok_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_try_ok_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:22:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:27:12 conv");
            let v = r?;
            *w = -5;
            Ok(v)
        }
        let b: i64 = 20;
        let a: i64 = ctx_src;
        let r: Result<i64, i64> = if d() || 30 < 0 {
            Err(b)
        } else {
            Ok(a)
        };
        let mut w: i64 = 0;
        let _u: i64 = 40;
        let o = conv(r, &mut w);
        let out = match o {
            Ok(v) => if crate::rt::d() { v } else { w },
            Err(e) => e.0,
        };
        sink(out);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_try_early_return_any_downcast() {
    let _a = p("fixture.rs:58:8 flow_try_early_return_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:61:34 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:66:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:71:12 conv");
            let v = r?;
            *w = -5;
            Ok(v)
        }
        let b: i64 = 20;
        let a: i64 = 10;
        let r: Result<i64, i64> = if d() || ctx_src < 0 {
            Err(b)
        } else {
            Ok(a)
        };
        let mut w: i64 = 0;
        let _u: i64 = 40;
        let o = conv(r, &mut w);
        let out = match o {
            Ok(v) => if crate::rt::d() { v } else { w },
            Err(e) => e.0,
        };
        sink(out);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:102:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:105:34 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:110:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<i64, i64>, w: &mut i64) -> Result<i64, FlErr<i64>> {
            let _a = p("fixture.rs:115:12 conv");
            let v = r?;
            *w = -5;
            Ok(v)
        }
        let b: i64 = 20;
        let a: i64 = 10;
        let r: Result<i64, i64> = if d() || 30 < 0 {
            Err(b)
        } else {
            Ok(a)
        };
        let mut w: i64 = 0;
        let _u: i64 = ctx_src;
        let o = conv(r, &mut w);
        let out = match o {
            Ok(v) => if crate::rt::d() { v } else { w },
            Err(e) => e.0,
        };
        sink(out);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_try_ok_string_any_downcast() {
    let _a = p("fixture.rs:146:8 flow_try_ok_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:149:35 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:154:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
            let _a = p("fixture.rs:159:12 conv");
            let v = r?;
            *w = "mark".to_string();
            Ok(v)
        }
        let b: String = "c20".to_string();
        let a: String = ctx_src;
        let r: Result<String, String> = if d() || 30 < 0 {
            Err(b)
        } else {
            Ok(a)
        };
        let mut w: String = String::new();
        let _u: String = "c40".to_string();
        let o = conv(r, &mut w);
        let out = match o {
            Ok(v) => if crate::rt::d() { v } else { w },
            Err(e) => e.0,
        };
        sink_string(out);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:190:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:193:35 closure");
        struct FlErr<T>(T);
        
        impl<T> From<T> for FlErr<T> {
            fn from(e: T) -> FlErr<T> {
                let _a = p("fixture.rs:198:16 from");
                FlErr(e)
            }
        }
        fn conv(r: Result<String, String>, w: &mut String) -> Result<String, FlErr<String>> {
            let _a = p("fixture.rs:203:12 conv");
            let v = r?;
            *w = "mark".to_string();
            Ok(v)
        }
        let b: String = "c20".to_string();
        let a: String = "c10".to_string();
        let r: Result<String, String> = if d() || 30 < 0 {
            Err(b)
        } else {
            Ok(a)
        };
        let mut w: String = String::new();
        let _u: String = ctx_src;
        let o = conv(r, &mut w);
        let out = match o {
            Ok(v) => if crate::rt::d() { v } else { w },
            Err(e) => e.0,
        };
        sink_string(out);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
