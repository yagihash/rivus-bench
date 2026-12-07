use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_i");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:23:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:32:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let _k = Gd { v: b, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        -5
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink(r);
}

pub fn flow_before_else_call() {
    let _a = p("fixture.rs:52:8 flow_before_else_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_before_else_generic() {
    let _a = p("fixture.rs:58:8 flow_before_else_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:64:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:73:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:82:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let _k = Gd { v: b, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        -5
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink(r);
}

pub fn flow_before_else_file() {
    let _a = p("fixture.rs:102:8 flow_before_else_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_before_else_pkg() {
    let _a = p("fixture.rs:108:8 flow_before_else_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_before_else_closure() {
    let _a = p("fixture.rs:114:8 flow_before_else_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:117:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:125:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:134:16 fl_get");
                let v = self.v.clone();
                if ok { Some(v) } else { None }
            }
        }
        let init: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(init);
        let b: i64 = 20;
        let a: i64 = ctx_src;
        let _k = Gd { v: b, log: &log };
        let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
            -5
        } else {
            let l = log.borrow();
            l[0].clone()
        };
        sink(r);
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
        let _k = Gd { v: b, log: &log };
        let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
            -5
        } else {
            let l = log.borrow();
            l[0].clone()
        };
        sink(r);
    }
}

pub fn flow_before_else_iface() {
    let _a = p("fixture.rs:201:8 flow_before_else_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_before_else_field() {
    let _a = p("fixture.rs:212:8 flow_before_else_field");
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
            let _a = p("fixture.rs:224:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:233:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let _k = Gd { v: b, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        -5
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink(r);
}

pub fn flow_before_else_elem() {
    let _a = p("fixture.rs:253:8 flow_before_else_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:264:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:273:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let _k = Gd { v: b, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        -5
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink(r);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:293:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_before_else_ref() {
    let _a = p("fixture.rs:298:8 flow_before_else_ref");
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
            let _a = p("fixture.rs:310:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:319:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let _k = Gd { v: b, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        -5
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:339:8 ctx_call_c");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:347:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:356:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let _k = Gd { v: b, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        -5
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:376:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:382:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:388:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:397:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:406:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let _k = Gd { v: b, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        -5
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:426:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:432:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:438:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:441:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:449:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:458:16 fl_get");
                let v = self.v.clone();
                if ok { Some(v) } else { None }
            }
        }
        let init: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(init);
        let b: i64 = ctx_src;
        let a: i64 = 10;
        let _k = Gd { v: b, log: &log };
        let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
            -5
        } else {
            let l = log.borrow();
            l[0].clone()
        };
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:487:8 CtxImplC::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:495:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:504:16 fl_get");
                let v = self.v.clone();
                if ok { Some(v) } else { None }
            }
        }
        let init: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(init);
        let b: i64 = ctx_src;
        let a: i64 = 10;
        let _k = Gd { v: b, log: &log };
        let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
            -5
        } else {
            let l = log.borrow();
            l[0].clone()
        };
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:525:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:536:8 ctrl_1_field");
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
            let _a = p("fixture.rs:548:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:557:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let _k = Gd { v: b, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        -5
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:577:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:588:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:597:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let _k = Gd { v: b, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        -5
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:617:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:622:8 ctrl_1_ref");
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
            let _a = p("fixture.rs:634:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:643:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let _k = Gd { v: b, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        -5
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    sink(r);
}
