use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_i");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:20:12 drop");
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
    if crate::rt::d() { first } else { second }
}

pub fn flow_drop_old_call() {
    let _a = p("fixture.rs:44:8 flow_drop_old_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_drop_old_generic() {
    let _a = p("fixture.rs:51:8 flow_drop_old_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:58:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:64:12 drop");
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
    if crate::rt::d() { first } else { second }
}

pub fn flow_drop_old_file() {
    let _a = p("fixture.rs:88:8 flow_drop_old_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_drop_old_pkg() {
    let _a = p("fixture.rs:95:8 flow_drop_old_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_drop_old_closure() {
    let _a = p("fixture.rs:102:8 flow_drop_old_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:105:18 closure");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:110:16 drop");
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
        if crate::rt::d() { first } else { second }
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
        let _a = p("fixture.rs:144:8 CtxImplI::run");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:149:16 drop");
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
        if crate::rt::d() { first } else { second }
    }
}

pub fn flow_drop_old_iface() {
    let _a = p("fixture.rs:174:8 flow_drop_old_iface");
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
        let _a = p("fixture.rs:187:8 CtxBoxI::run");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:192:16 drop");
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
        self.f = if crate::rt::d() { first } else { second };
    }
}

pub fn flow_drop_old_field() {
    let _a = p("fixture.rs:217:8 flow_drop_old_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:226:8 ctx_elem_i");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:231:12 drop");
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
    [if crate::rt::d() { first } else { second }]
}

pub fn flow_drop_old_elem() {
    let _a = p("fixture.rs:255:8 flow_drop_old_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:263:8 ctx_out_i");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:268:12 drop");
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
    *ctx_o = if crate::rt::d() { first } else { second };
}

pub fn flow_drop_old_ref() {
    let _a = p("fixture.rs:292:8 flow_drop_old_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:301:8 ctx_call_c");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:306:12 drop");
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
    if crate::rt::d() { first } else { second }
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:330:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:337:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:344:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:350:12 drop");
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
    if crate::rt::d() { first } else { second }
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:374:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:381:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:388:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:391:18 closure");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:396:16 drop");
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
        if crate::rt::d() { first } else { second }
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
        let _a = p("fixture.rs:430:8 CtxImplC::run");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:435:16 drop");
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
        if crate::rt::d() { first } else { second }
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:460:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:473:8 CtxBoxC::run");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:478:16 drop");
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
        self.f = if crate::rt::d() { first } else { second };
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:503:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:512:8 ctx_elem_c");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:517:12 drop");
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
    [if crate::rt::d() { first } else { second }]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:541:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:549:8 ctx_out_c");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:554:12 drop");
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
    *ctx_o = if crate::rt::d() { first } else { second };
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:578:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
