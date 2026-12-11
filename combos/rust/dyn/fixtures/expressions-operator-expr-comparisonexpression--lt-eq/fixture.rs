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
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:24:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:31:16 key");
                let n = self.len() - 2;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:41:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:48:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = ctx_src;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = 20;
        let r = (a <= b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x <= y) as i64;
        sink(r * 2 + s);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:77:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:80:34 closure");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:87:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:94:16 key");
                let n = self.len() - 2;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:104:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:111:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: i64 = 10;
        let b0: i64 = 30;
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a <= b) as i64;
        let e0: i64 = 50;
        let g0: i64 = 70;
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x <= y) as i64;
        sink(r * 2 + s);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_left_string_any_downcast() {
    let _a = p("fixture.rs:140:8 flow_left_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:143:35 closure");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:150:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:157:16 key");
                let n = self.len() - 2;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:167:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:174:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = ctx_src;
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = "c20".to_string();
        let r = (a <= b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x <= y) as i64;
        sink(r * 2 + s);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:203:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:206:35 closure");
        trait OvK: Sized {
            fn key(self) -> Self;
        }
        
        impl OvK for i64 {
            fn key(self) -> i64 {
                let _a = p("fixture.rs:213:16 key");
                self & 3
            }
        }
        
        impl OvK for String {
            fn key(self) -> String {
                let _a = p("fixture.rs:220:16 key");
                let n = self.len() - 2;
                self[n..].to_string()
            }
        }
        
        struct OvC<T>(T);
        
        impl<T: PartialEq> PartialEq for OvC<T> {
            fn eq(&self, o: &OvC<T>) -> bool {
                let _a = p("fixture.rs:230:16 eq");
                self.0 == o.0
            }
        }
        
        impl<T: PartialOrd> PartialOrd for OvC<T> {
            fn partial_cmp(&self, o: &OvC<T>) -> Option<std::cmp::Ordering> {
                let _a = p("fixture.rs:237:16 partial_cmp");
                self.0.partial_cmp(&o.0)
            }
        }
        let a0: String = "c10".to_string();
        let b0: String = "c30".to_string();
        let a = a0.key();
        let b = b0.key();
        let _k = ctx_src;
        let r = (a <= b) as i64;
        let e0: String = "c50".to_string();
        let g0: String = "c70".to_string();
        let e1 = e0.key();
        let g1 = g0.key();
        let x = OvC(e1);
        let y = OvC(g1);
        let s = (x <= y) as i64;
        sink(r * 2 + s);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
