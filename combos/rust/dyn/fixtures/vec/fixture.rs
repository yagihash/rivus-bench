use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_vec_clone_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_vec_clone_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:23:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: 20 };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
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
        let _a = p("fixture.rs:44:8 CtxObjE::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:50:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: 20 };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    }
}

pub fn flow_vec_clone_any_method() {
    let _a = p("fixture.rs:63:8 flow_vec_clone_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:74:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:77:34 closure");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:83:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: 10 };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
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
        let _a = p("fixture.rs:104:8 CtxObjC::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:110:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: 10 };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:123:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_vec_clone_string_any_downcast() {
    let _a = p("fixture.rs:134:8 flow_vec_clone_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:137:35 closure");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:143:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: "c20".to_string() };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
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
        let _a = p("fixture.rs:164:8 CtxObjSE::run");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:170:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: "c20".to_string() };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    }
}

pub fn flow_vec_clone_string_any_method() {
    let _a = p("fixture.rs:183:8 flow_vec_clone_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:194:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:197:35 closure");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:203:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: "c10".to_string() };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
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
        let _a = p("fixture.rs:224:8 CtxObjSC::run");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:230:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: "c10".to_string() };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:243:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
