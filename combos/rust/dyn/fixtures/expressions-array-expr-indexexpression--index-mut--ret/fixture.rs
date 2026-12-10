use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_written_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_written_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:23:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:30:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = ctx_src;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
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
        let _a = p("fixture.rs:56:8 CtxObjE::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:62:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:69:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = ctx_src;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}

pub fn flow_written_any_method() {
    let _a = p("fixture.rs:86:8 flow_written_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:98:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:101:34 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:107:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:114:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = 30;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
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
        let _a = p("fixture.rs:140:8 CtxObjC::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:146:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:153:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = 30;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:170:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
