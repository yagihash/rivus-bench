use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_left_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_left_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:21:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:27:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:37:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: i64 = 30;
        let kv = ku.clone();
        let ka: i64 = ctx_src;
        let kb: i64 = 20;
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:68:8 CtxObjE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:72:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:78:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:88:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: i64 = 30;
        let kv = ku.clone();
        let ka: i64 = ctx_src;
        let kb: i64 = 20;
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        r
    }
}

pub fn flow_left_any_method() {
    let _a = p("fixture.rs:110:8 flow_left_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:122:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:125:34 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:129:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:135:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:145:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: i64 = ctx_src;
        let kv = ku.clone();
        let ka: i64 = 10;
        let kb: i64 = 20;
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        r
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:176:8 CtxObjC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 {
            fn fl_key(self) -> i64 {
                let _a = p("fixture.rs:180:16 FlKey::fl_key");
                self & 1
            }
        }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:186:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:196:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: i64 = ctx_src;
        let kv = ku.clone();
        let ka: i64 = 10;
        let kb: i64 = 20;
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:218:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
