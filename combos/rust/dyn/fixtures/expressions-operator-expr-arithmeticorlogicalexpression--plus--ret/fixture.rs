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
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:25:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:30:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:37:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:42:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:52:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _k = 30;
        let r = a + &b;
        let d: i64 = 40;
        let e: i64 = 50;
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        o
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
        let _a = p("fixture.rs:81:8 CtxObjE::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:89:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:94:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:101:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:106:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:116:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _k = 30;
        let r = a + &b;
        let d: i64 = 40;
        let e: i64 = 50;
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        o
    }
}

pub fn flow_left_any_method() {
    let _a = p("fixture.rs:136:8 flow_left_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:148:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:151:34 closure");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:159:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:164:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:171:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:176:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:186:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let _k = ctx_src;
        let r = a + &b;
        let d: i64 = 40;
        let e: i64 = 50;
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        o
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
        let _a = p("fixture.rs:215:8 CtxObjC::run");
        trait OvJ: Sized {
            fn plus(self, o: &Self) -> Self;
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus(self, o: &i64) -> i64 {
                let _a = p("fixture.rs:223:16 plus");
                self + o
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:228:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus(self, o: &String) -> String {
                let _a = p("fixture.rs:235:16 plus");
                self + o
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:240:16 join");
                self + &o
            }
        }
        
        struct OvW<T>(T);
        
        impl<T: OvJ> std::ops::Add for OvW<T> {
            type Output = OvW<T>;
            fn add(self, o: OvW<T>) -> OvW<T> {
                let _a = p("fixture.rs:250:16 add");
                let v = self.0.plus(&o.0);
                OvW(v)
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let _k = ctx_src;
        let r = a + &b;
        let d: i64 = 40;
        let e: i64 = 50;
        let x = OvW(d);
        let y = OvW(e);
        let q = x + y;
        let o = r.join(q.0);
        o
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:270:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
