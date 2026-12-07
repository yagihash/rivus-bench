use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_i");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:20:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:29:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink(r);
    let _ = &k;
}

pub fn flow_after_arm_call() {
    let _a = p("fixture.rs:54:8 flow_after_arm_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_after_arm_generic() {
    let _a = p("fixture.rs:60:8 flow_after_arm_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:66:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:75:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:84:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink(r);
    let _ = &k;
}

pub fn flow_after_arm_closure() {
    let _a = p("fixture.rs:109:8 flow_after_arm_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:112:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:120:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:129:16 fl_get");
                let v = self.v.clone();
                if ok { Some(v) } else { None }
            }
        }
        let init: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(init);
        let b: i64 = 20;
        let a: i64 = ctx_src;
        let m: i64 = -5;
        let k = Gd { v: b, log: &log };
        match (Gd { v: a, log: &log }).fl_get(false) {
            Some(_v) => {}
            None => {
                let mut g = log.borrow_mut();
                g.push(m);
            }
        }
        let l = log.borrow();
        let r = l[1].clone();
        sink(r);
        let _ = &k;
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:163:8 CtxImplI::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:171:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:180:16 fl_get");
                let v = self.v.clone();
                if ok { Some(v) } else { None }
            }
        }
        let init: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(init);
        let b: i64 = 20;
        let a: i64 = ctx_src;
        let m: i64 = -5;
        let k = Gd { v: b, log: &log };
        match (Gd { v: a, log: &log }).fl_get(false) {
            Some(_v) => {}
            None => {
                let mut g = log.borrow_mut();
                g.push(m);
            }
        }
        let l = log.borrow();
        let r = l[1].clone();
        sink(r);
        let _ = &k;
    }
}

pub fn flow_after_arm_iface() {
    let _a = p("fixture.rs:206:8 flow_after_arm_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_after_arm_field() {
    let _a = p("fixture.rs:217:8 flow_after_arm_field");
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
            let _a = p("fixture.rs:229:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:238:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink(r);
    let _ = &k;
}

pub fn flow_after_arm_elem() {
    let _a = p("fixture.rs:263:8 flow_after_arm_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:274:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:283:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink(r);
    let _ = &k;
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:308:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_after_arm_ref() {
    let _a = p("fixture.rs:313:8 flow_after_arm_ref");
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
            let _a = p("fixture.rs:325:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:334:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink(r);
    let _ = &k;
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:359:8 ctx_call_c");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:367:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:376:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink(r);
    let _ = &k;
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:401:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:407:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:413:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:422:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:431:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink(r);
    let _ = &k;
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:456:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:459:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:467:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:476:16 fl_get");
                let v = self.v.clone();
                if ok { Some(v) } else { None }
            }
        }
        let init: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(init);
        let b: i64 = ctx_src;
        let a: i64 = 10;
        let m: i64 = -5;
        let k = Gd { v: b, log: &log };
        match (Gd { v: a, log: &log }).fl_get(false) {
            Some(_v) => {}
            None => {
                let mut g = log.borrow_mut();
                g.push(m);
            }
        }
        let l = log.borrow();
        let r = l[1].clone();
        sink(r);
        let _ = &k;
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:510:8 CtxImplC::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:518:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:527:16 fl_get");
                let v = self.v.clone();
                if ok { Some(v) } else { None }
            }
        }
        let init: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(init);
        let b: i64 = ctx_src;
        let a: i64 = 10;
        let m: i64 = -5;
        let k = Gd { v: b, log: &log };
        match (Gd { v: a, log: &log }).fl_get(false) {
            Some(_v) => {}
            None => {
                let mut g = log.borrow_mut();
                g.push(m);
            }
        }
        let l = log.borrow();
        let r = l[1].clone();
        sink(r);
        let _ = &k;
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:553:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:564:8 ctrl_1_field");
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
            let _a = p("fixture.rs:576:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:585:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink(r);
    let _ = &k;
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:610:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:621:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:630:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink(r);
    let _ = &k;
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:655:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:660:8 ctrl_1_ref");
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
            let _a = p("fixture.rs:672:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:681:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    sink(r);
    let _ = &k;
}
