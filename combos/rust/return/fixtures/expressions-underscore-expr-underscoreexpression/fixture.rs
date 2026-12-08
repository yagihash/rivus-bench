use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:20:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    if crate::rt::d() { x } else { first }
}

pub fn flow_destructure_call() {
    let _a = p("fixture.rs:42:8 flow_destructure_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_destructure_generic() {
    let _a = p("fixture.rs:49:8 flow_destructure_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:56:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:65:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    if crate::rt::d() { x } else { first }
}

pub fn flow_destructure_closure() {
    let _a = p("fixture.rs:87:8 flow_destructure_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:90:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:98:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: i64;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        if crate::rt::d() { x } else { first }
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:130:8 CtxImplE::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:138:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: i64;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        if crate::rt::d() { x } else { first }
    }
}

pub fn flow_destructure_iface() {
    let _a = p("fixture.rs:161:8 flow_destructure_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:174:8 CtxBoxE::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:182:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: i64;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        self.f = if crate::rt::d() { x } else { first };
    }
}

pub fn flow_destructure_field() {
    let _a = p("fixture.rs:205:8 flow_destructure_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:214:8 ctx_elem_e");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:222:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    [if crate::rt::d() { x } else { first }]
}

pub fn flow_destructure_elem() {
    let _a = p("fixture.rs:244:8 flow_destructure_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:252:8 ctx_out_e");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:260:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    *ctx_o = if crate::rt::d() { x } else { first };
}

pub fn flow_destructure_ref() {
    let _a = p("fixture.rs:282:8 flow_destructure_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:291:8 ctx_call_i");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:299:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    if crate::rt::d() { x } else { first }
}

pub fn flow_drop_value_call() {
    let _a = p("fixture.rs:321:8 flow_drop_value_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_drop_value_generic() {
    let _a = p("fixture.rs:328:8 flow_drop_value_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:335:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:344:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    if crate::rt::d() { x } else { first }
}

pub fn flow_drop_value_closure() {
    let _a = p("fixture.rs:366:8 flow_drop_value_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:369:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:377:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: i64;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        if crate::rt::d() { x } else { first }
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:409:8 CtxImplI::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:417:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: i64;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        if crate::rt::d() { x } else { first }
    }
}

pub fn flow_drop_value_iface() {
    let _a = p("fixture.rs:440:8 flow_drop_value_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxI {
    f: i64,
}

impl CtxBoxI {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:453:8 CtxBoxI::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:461:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: i64;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        self.f = if crate::rt::d() { x } else { first };
    }
}

pub fn flow_drop_value_field() {
    let _a = p("fixture.rs:484:8 flow_drop_value_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:493:8 ctx_elem_i");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:501:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    [if crate::rt::d() { x } else { first }]
}

pub fn flow_drop_value_elem() {
    let _a = p("fixture.rs:523:8 flow_drop_value_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:531:8 ctx_out_i");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:539:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    *ctx_o = if crate::rt::d() { x } else { first };
}

pub fn flow_drop_value_ref() {
    let _a = p("fixture.rs:561:8 flow_drop_value_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:570:8 ctx_call_c");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:578:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let c: i64 = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    if crate::rt::d() { x } else { first }
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:600:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:607:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:614:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:623:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let c: i64 = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    if crate::rt::d() { x } else { first }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:645:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:648:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:656:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let c: i64 = 30;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: i64;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        if crate::rt::d() { x } else { first }
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:688:8 CtxImplC::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:696:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let c: i64 = 30;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: i64;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        if crate::rt::d() { x } else { first }
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:719:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:732:8 CtxBoxC::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:740:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let c: i64 = 30;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: i64;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        self.f = if crate::rt::d() { x } else { first };
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:763:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:772:8 ctx_elem_c");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:780:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let c: i64 = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    [if crate::rt::d() { x } else { first }]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:802:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:810:8 ctx_out_c");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:818:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let c: i64 = 30;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: i64;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    *ctx_o = if crate::rt::d() { x } else { first };
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:840:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
