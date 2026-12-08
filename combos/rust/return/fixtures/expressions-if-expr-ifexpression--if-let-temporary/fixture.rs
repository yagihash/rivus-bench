use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) -> i64 {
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
    let _k = Gd { v: b, log: &log };
    let r: i64 = if let Some(_v) = (Gd { v: a, log: &log }).fl_get(false) {
        -5
    } else {
        let l = log.borrow();
        l[0].clone()
    };
    r
}

pub fn flow_before_else_call() {
    let _a = p("fixture.rs:49:8 flow_before_else_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_before_else_generic() {
    let _a = p("fixture.rs:56:8 flow_before_else_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:63:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:72:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:81:12 fl_get");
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
    r
}

pub fn flow_before_else_closure() {
    let _a = p("fixture.rs:101:8 flow_before_else_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:104:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:112:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:121:16 fl_get");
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
        r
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
        let _a = p("fixture.rs:151:8 CtxImplI::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:159:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:168:16 fl_get");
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
        r
    }
}

pub fn flow_before_else_iface() {
    let _a = p("fixture.rs:189:8 flow_before_else_iface");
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
        let _a = p("fixture.rs:202:8 CtxBoxI::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:210:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:219:16 fl_get");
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
        self.f = r;
    }
}

pub fn flow_before_else_field() {
    let _a = p("fixture.rs:240:8 flow_before_else_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:249:8 ctx_elem_i");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:257:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:266:12 fl_get");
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
    [r]
}

pub fn flow_before_else_elem() {
    let _a = p("fixture.rs:286:8 flow_before_else_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:294:8 ctx_out_i");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:302:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:311:12 fl_get");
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
    *ctx_o = r;
}

pub fn flow_before_else_ref() {
    let _a = p("fixture.rs:331:8 flow_before_else_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:340:8 ctx_call_c");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:348:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:357:12 fl_get");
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
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:377:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:384:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:391:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:400:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:409:12 fl_get");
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
    r
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:429:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:432:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:440:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:449:16 fl_get");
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
        r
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
        let _a = p("fixture.rs:479:8 CtxImplC::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:487:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:496:16 fl_get");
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
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:517:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:530:8 CtxBoxC::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:538:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:547:16 fl_get");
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
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:568:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:577:8 ctx_elem_c");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:585:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:594:12 fl_get");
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
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:614:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:622:8 ctx_out_c");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:630:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:639:12 fl_get");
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
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:659:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
