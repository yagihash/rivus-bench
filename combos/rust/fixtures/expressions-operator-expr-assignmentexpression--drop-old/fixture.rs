use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_i");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:17:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn flow_drop_old_call() {
    let _a = p("fixture.rs:41:8 flow_drop_old_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_drop_old_generic() {
    let _a = p("fixture.rs:47:8 flow_drop_old_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:53:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:59:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn flow_drop_old_closure() {
    let _a = p("fixture.rs:83:8 flow_drop_old_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:86:18 closure");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:91:16 drop");
                let v = self.0.clone();
                let mut l = self.1.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _k = 30;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        {
            let mut x = OvD(a, &log);
            let _ = &x;
            x = OvD(b, &log);
            let _ = &x;
        }
        let l = log.borrow();
        let first = l[0].clone();
        let second = l[1].clone();
        sink(if crate::rt::d() { first } else { second });
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:124:8 CtxImplI::run");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:129:16 drop");
                let v = self.0.clone();
                let mut l = self.1.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _k = 30;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        {
            let mut x = OvD(a, &log);
            let _ = &x;
            x = OvD(b, &log);
            let _ = &x;
        }
        let l = log.borrow();
        let first = l[0].clone();
        let second = l[1].clone();
        sink(if crate::rt::d() { first } else { second });
    }
}

pub fn flow_drop_old_iface() {
    let _a = p("fixture.rs:154:8 flow_drop_old_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_drop_old_field() {
    let _a = p("fixture.rs:165:8 flow_drop_old_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:174:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn flow_drop_old_elem() {
    let _a = p("fixture.rs:198:8 flow_drop_old_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:206:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:230:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_drop_old_ref() {
    let _a = p("fixture.rs:235:8 flow_drop_old_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:244:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _k = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:268:8 ctx_call_c");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:273:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:297:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:303:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:309:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:315:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:339:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:342:18 closure");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:347:16 drop");
                let v = self.0.clone();
                let mut l = self.1.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let _k = ctx_src;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        {
            let mut x = OvD(a, &log);
            let _ = &x;
            x = OvD(b, &log);
            let _ = &x;
        }
        let l = log.borrow();
        let first = l[0].clone();
        let second = l[1].clone();
        sink(if crate::rt::d() { first } else { second });
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:380:8 CtxImplC::run");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:385:16 drop");
                let v = self.0.clone();
                let mut l = self.1.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let _k = ctx_src;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        {
            let mut x = OvD(a, &log);
            let _ = &x;
            x = OvD(b, &log);
            let _ = &x;
        }
        let l = log.borrow();
        let first = l[0].clone();
        let second = l[1].clone();
        sink(if crate::rt::d() { first } else { second });
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:410:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:421:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:430:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:454:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:462:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:486:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:491:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:500:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let _k = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    {
        let mut x = OvD(a, &log);
        let _ = &x;
        x = OvD(b, &log);
        let _ = &x;
    }
    let l = log.borrow();
    let first = l[0].clone();
    let second = l[1].clone();
    sink(if crate::rt::d() { first } else { second });
}
