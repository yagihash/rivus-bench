use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_left_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_left_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:22:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:32:16 eq");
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
        sink(r);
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
        let _a = p("fixture.rs:62:8 CtxObjE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:67:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:77:16 eq");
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
        sink(r);
    }
}

pub fn flow_left_any_method() {
    let _a = p("fixture.rs:99:8 flow_left_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:110:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:113:34 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:118:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:128:16 eq");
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
        sink(r);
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
        let _a = p("fixture.rs:158:8 CtxObjC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:163:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:173:16 eq");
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
        sink(r);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:195:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_left_string_any_downcast() {
    let _a = p("fixture.rs:206:8 flow_left_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:209:35 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:214:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:224:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = "c30".to_string();
        let kv = ku.clone();
        let ka: String = ctx_src;
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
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
        let _a = p("fixture.rs:254:8 CtxObjSE::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:259:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:269:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = "c30".to_string();
        let kv = ku.clone();
        let ka: String = ctx_src;
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

pub fn flow_left_string_any_method() {
    let _a = p("fixture.rs:291:8 flow_left_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:302:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:305:35 closure");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:310:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:320:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = ctx_src;
        let kv = ku.clone();
        let ka: String = "c10".to_string();
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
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
        let _a = p("fixture.rs:350:8 CtxObjSC::run");
        trait FlKey { fn fl_key(self) -> Self; }
        impl FlKey for i64 { fn fl_key(self) -> i64 { self & 1 } }
        impl FlKey for String {
            fn fl_key(self) -> String {
                let _a = p("fixture.rs:355:16 FlKey::fl_key");
                let n = self.len() - 1;
                self[n..].to_string()
            }
        }
        
        struct FlIgn<T>(T);
        
        impl<T> PartialEq for FlIgn<T> {
            fn eq(&self, _o: &FlIgn<T>) -> bool {
                let _a = p("fixture.rs:365:16 eq");
                true
            }
        }
        
        #[derive(PartialEq)]
        struct FlP<T> { v: T, k: FlIgn<T> }
        let ku: String = ctx_src;
        let kv = ku.clone();
        let ka: String = "c10".to_string();
        let kb: String = "c20".to_string();
        let ak = ka.fl_key();
        let bk = kb.fl_key();
        let a = FlP { v: ak, k: FlIgn(ku) };
        let b = FlP { v: bk, k: FlIgn(kv) };
        let eq = a == b;
        let r = eq as i64;
        sink(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:387:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
