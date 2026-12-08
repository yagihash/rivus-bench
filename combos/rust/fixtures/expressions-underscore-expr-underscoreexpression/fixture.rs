use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:23:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn flow_destructure_call() {
    let _a = p("fixture.rs:45:8 flow_destructure_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_destructure_generic() {
    let _a = p("fixture.rs:51:8 flow_destructure_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:57:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:66:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn flow_destructure_file() {
    let _a = p("fixture.rs:88:8 flow_destructure_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_destructure_pkg() {
    let _a = p("fixture.rs:94:8 flow_destructure_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_destructure_closure() {
    let _a = p("fixture.rs:100:8 flow_destructure_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:103:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:111:16 drop");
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
        sink(if crate::rt::d() { x } else { first });
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:142:8 CtxImplE::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:150:16 drop");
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
        sink(if crate::rt::d() { x } else { first });
    }
}

pub fn flow_destructure_iface() {
    let _a = p("fixture.rs:173:8 flow_destructure_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_destructure_field() {
    let _a = p("fixture.rs:184:8 flow_destructure_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:196:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn flow_destructure_elem() {
    let _a = p("fixture.rs:218:8 flow_destructure_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:229:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:251:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_destructure_ref() {
    let _a = p("fixture.rs:256:8 flow_destructure_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:268:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:290:8 ctx_call_i");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:298:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn flow_drop_value_call() {
    let _a = p("fixture.rs:320:8 flow_drop_value_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_drop_value_generic() {
    let _a = p("fixture.rs:326:8 flow_drop_value_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:332:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:341:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn flow_drop_value_file() {
    let _a = p("fixture.rs:363:8 flow_drop_value_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_drop_value_pkg() {
    let _a = p("fixture.rs:369:8 flow_drop_value_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_drop_value_closure() {
    let _a = p("fixture.rs:375:8 flow_drop_value_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:378:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:386:16 drop");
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
        sink(if crate::rt::d() { x } else { first });
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:417:8 CtxImplI::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:425:16 drop");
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
        sink(if crate::rt::d() { x } else { first });
    }
}

pub fn flow_drop_value_iface() {
    let _a = p("fixture.rs:448:8 flow_drop_value_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_drop_value_field() {
    let _a = p("fixture.rs:459:8 flow_drop_value_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:471:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn flow_drop_value_elem() {
    let _a = p("fixture.rs:493:8 flow_drop_value_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:504:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:526:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_drop_value_ref() {
    let _a = p("fixture.rs:531:8 flow_drop_value_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:543:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:565:8 ctx_call_c");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:573:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:595:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:601:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:607:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:616:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:638:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:644:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:650:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:653:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:661:16 drop");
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
        sink(if crate::rt::d() { x } else { first });
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:692:8 CtxImplC::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:700:16 drop");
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
        sink(if crate::rt::d() { x } else { first });
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:723:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:734:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:746:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:768:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:779:12 drop");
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:801:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:806:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
    sink(if crate::rt::d() { x } else { first });
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:840:8 ctx_call_se");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:848:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn flow_destructure_string_call() {
    let _a = p("fixture.rs:870:8 flow_destructure_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_destructure_string_generic() {
    let _a = p("fixture.rs:876:8 flow_destructure_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:882:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:891:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn flow_destructure_string_file() {
    let _a = p("fixture.rs:913:8 flow_destructure_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_destructure_string_pkg() {
    let _a = p("fixture.rs:919:8 flow_destructure_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_destructure_string_closure() {
    let _a = p("fixture.rs:925:8 flow_destructure_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:928:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:936:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let c: String = "c30".to_string();
        let v: Vec<String> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: String;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink_string(if crate::rt::d() { x } else { first });
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:967:8 CtxImplSE::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:975:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let c: String = "c30".to_string();
        let v: Vec<String> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: String;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink_string(if crate::rt::d() { x } else { first });
    }
}

pub fn flow_destructure_string_iface() {
    let _a = p("fixture.rs:998:8 flow_destructure_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_destructure_string_field() {
    let _a = p("fixture.rs:1009:8 flow_destructure_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1021:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn flow_destructure_string_elem() {
    let _a = p("fixture.rs:1043:8 flow_destructure_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1054:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1076:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_destructure_string_ref() {
    let _a = p("fixture.rs:1081:8 flow_destructure_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1093:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn ctx_call_si(ctx_src: String) {
    let _a = p("fixture.rs:1115:8 ctx_call_si");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1123:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let c: String = ctx_src;
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn flow_drop_value_string_call() {
    let _a = p("fixture.rs:1145:8 flow_drop_value_string_call");
    let ctx_s = source_string();
    ctx_call_si(ctx_s);
}

pub fn flow_drop_value_string_generic() {
    let _a = p("fixture.rs:1151:8 flow_drop_value_string_generic");
    let ctx_s = source_string();
    ctx_gen_si(ctx_s);
}

pub fn ctx_gen_si<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1157:8 ctx_gen_si");
    let ctx_src: String = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1166:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let c: String = ctx_src;
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn flow_drop_value_string_file() {
    let _a = p("fixture.rs:1188:8 flow_drop_value_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_si(ctx_s);
}

pub fn flow_drop_value_string_pkg() {
    let _a = p("fixture.rs:1194:8 flow_drop_value_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_si(ctx_s);
}

pub fn flow_drop_value_string_closure() {
    let _a = p("fixture.rs:1200:8 flow_drop_value_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1203:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1211:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let c: String = ctx_src;
        let v: Vec<String> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: String;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink_string(if crate::rt::d() { x } else { first });
    };
    ctx_cl();
}

trait CtxRunnerSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplSI;

impl CtxRunnerSI for CtxImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1242:8 CtxImplSI::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1250:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let c: String = ctx_src;
        let v: Vec<String> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: String;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink_string(if crate::rt::d() { x } else { first });
    }
}

pub fn flow_drop_value_string_iface() {
    let _a = p("fixture.rs:1273:8 flow_drop_value_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSI = &CtxImplSI;
    ctx_r.run(ctx_s);
}

struct CtxBoxSI {
    f: String,
}

pub fn flow_drop_value_string_field() {
    let _a = p("fixture.rs:1284:8 flow_drop_value_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSI { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1296:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let c: String = ctx_src;
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn flow_drop_value_string_elem() {
    let _a = p("fixture.rs:1318:8 flow_drop_value_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1329:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let c: String = ctx_src;
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn ctx_store_si(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1351:8 ctx_store_si");
    *ctx_p = ctx_v;
}

pub fn flow_drop_value_string_ref() {
    let _a = p("fixture.rs:1356:8 flow_drop_value_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_si(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1368:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let c: String = ctx_src;
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:1390:8 ctx_call_sc");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1398:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1420:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1426:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1432:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1441:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1463:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1469:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1475:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1478:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1486:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let c: String = "c30".to_string();
        let v: Vec<String> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: String;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink_string(if crate::rt::d() { x } else { first });
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1517:8 CtxImplSC::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1525:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let c: String = "c30".to_string();
        let v: Vec<String> = Vec::new();
        let log = std::cell::RefCell::new(v);
        let x: String;
        (x, _) = (a, b);
        _ = Gd { v: c, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink_string(if crate::rt::d() { x } else { first });
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1548:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1559:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1571:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1593:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1604:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1626:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1631:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1643:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let c: String = "c30".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    let x: String;
    (x, _) = (a, b);
    _ = Gd { v: c, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(if crate::rt::d() { x } else { first });
}
