use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_elem_first_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_elem_first_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:21:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:27:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let u: i64 = 30;
        let s: &[i64] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink(m);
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
        let _a = p("fixture.rs:52:8 CtxObjE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:56:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:62:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let u: i64 = 30;
        let s: &[i64] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink(m);
    }
}

pub fn flow_elem_first_any_method() {
    let _a = p("fixture.rs:79:8 flow_elem_first_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:90:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:93:34 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:97:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:103:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let u: i64 = ctx_src;
        let s: &[i64] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink(m);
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
        let _a = p("fixture.rs:128:8 CtxObjC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:132:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:138:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let u: i64 = ctx_src;
        let s: &[i64] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink(m);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:155:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_elem_first_string_any_downcast() {
    let _a = p("fixture.rs:166:8 flow_elem_first_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:169:35 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:173:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:179:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = "c30".to_string();
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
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
        let _a = p("fixture.rs:204:8 CtxObjSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:208:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:214:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = "c30".to_string();
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    }
}

pub fn flow_elem_first_string_any_method() {
    let _a = p("fixture.rs:231:8 flow_elem_first_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:242:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:245:35 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:249:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:255:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = ctx_src;
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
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
        let _a = p("fixture.rs:280:8 CtxObjSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:284:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:290:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = ctx_src;
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:307:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
