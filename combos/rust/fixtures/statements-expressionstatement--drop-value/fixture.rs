use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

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
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(first);
    let _ = &g;
}

pub fn flow_drop_value_call() {
    let _a = p("fixture.rs:44:8 flow_drop_value_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_drop_value_generic() {
    let _a = p("fixture.rs:50:8 flow_drop_value_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:56:8 ctx_gen_i");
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
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(first);
    let _ = &g;
}

pub fn flow_drop_value_file() {
    let _a = p("fixture.rs:86:8 flow_drop_value_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_drop_value_pkg() {
    let _a = p("fixture.rs:92:8 flow_drop_value_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_drop_value_closure() {
    let _a = p("fixture.rs:98:8 flow_drop_value_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:101:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:109:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        Gd { v: a, log: &log };
        let g = Gd { v: b, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink(first);
        let _ = &g;
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:139:8 CtxImplI::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:147:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        Gd { v: a, log: &log };
        let g = Gd { v: b, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink(first);
        let _ = &g;
    }
}

pub fn flow_drop_value_iface() {
    let _a = p("fixture.rs:169:8 flow_drop_value_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_drop_value_field() {
    let _a = p("fixture.rs:180:8 flow_drop_value_field");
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
            let _a = p("fixture.rs:192:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(first);
    let _ = &g;
}

pub fn flow_drop_value_elem() {
    let _a = p("fixture.rs:213:8 flow_drop_value_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:224:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(first);
    let _ = &g;
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:245:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_drop_value_ref() {
    let _a = p("fixture.rs:250:8 flow_drop_value_ref");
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
            let _a = p("fixture.rs:262:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(first);
    let _ = &g;
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:283:8 ctx_call_c");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:291:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(first);
    let _ = &g;
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:312:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:318:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:324:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:333:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(first);
    let _ = &g;
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:354:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:360:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:366:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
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
        let b: i64 = ctx_src;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        Gd { v: a, log: &log };
        let g = Gd { v: b, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink(first);
        let _ = &g;
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:407:8 CtxImplC::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:415:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let v: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(v);
        Gd { v: a, log: &log };
        let g = Gd { v: b, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink(first);
        let _ = &g;
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:437:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:448:8 ctrl_1_field");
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
            let _a = p("fixture.rs:460:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(first);
    let _ = &g;
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:481:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:492:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(first);
    let _ = &g;
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:513:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:518:8 ctrl_1_ref");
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
            let _a = p("fixture.rs:530:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let v: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink(first);
    let _ = &g;
}

pub fn ctx_call_si(ctx_src: String) {
    let _a = p("fixture.rs:551:8 ctx_call_si");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:559:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}

pub fn flow_drop_value_string_call() {
    let _a = p("fixture.rs:580:8 flow_drop_value_string_call");
    let ctx_s = source_string();
    ctx_call_si(ctx_s);
}

pub fn flow_drop_value_string_generic() {
    let _a = p("fixture.rs:586:8 flow_drop_value_string_generic");
    let ctx_s = source_string();
    ctx_gen_si(ctx_s);
}

pub fn ctx_gen_si<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:592:8 ctx_gen_si");
    let ctx_src: String = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:601:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}

pub fn flow_drop_value_string_file() {
    let _a = p("fixture.rs:622:8 flow_drop_value_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_si(ctx_s);
}

pub fn flow_drop_value_string_pkg() {
    let _a = p("fixture.rs:628:8 flow_drop_value_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_si(ctx_s);
}

pub fn flow_drop_value_string_closure() {
    let _a = p("fixture.rs:634:8 flow_drop_value_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:637:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:645:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let v: Vec<String> = Vec::new();
        let log = std::cell::RefCell::new(v);
        Gd { v: a, log: &log };
        let g = Gd { v: b, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink_string(first);
        let _ = &g;
    };
    ctx_cl();
}

trait CtxRunnerSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplSI;

impl CtxRunnerSI for CtxImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:675:8 CtxImplSI::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:683:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let v: Vec<String> = Vec::new();
        let log = std::cell::RefCell::new(v);
        Gd { v: a, log: &log };
        let g = Gd { v: b, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink_string(first);
        let _ = &g;
    }
}

pub fn flow_drop_value_string_iface() {
    let _a = p("fixture.rs:705:8 flow_drop_value_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSI = &CtxImplSI;
    ctx_r.run(ctx_s);
}

struct CtxBoxSI {
    f: String,
}

pub fn flow_drop_value_string_field() {
    let _a = p("fixture.rs:716:8 flow_drop_value_string_field");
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
            let _a = p("fixture.rs:728:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}

pub fn flow_drop_value_string_elem() {
    let _a = p("fixture.rs:749:8 flow_drop_value_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:760:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}

pub fn ctx_store_si(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:781:8 ctx_store_si");
    *ctx_p = ctx_v;
}

pub fn flow_drop_value_string_ref() {
    let _a = p("fixture.rs:786:8 flow_drop_value_string_ref");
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
            let _a = p("fixture.rs:798:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:819:8 ctx_call_sc");
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:827:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:848:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:854:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:860:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:869:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:890:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:896:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:902:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:905:18 closure");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:913:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let v: Vec<String> = Vec::new();
        let log = std::cell::RefCell::new(v);
        Gd { v: a, log: &log };
        let g = Gd { v: b, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink_string(first);
        let _ = &g;
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:943:8 CtxImplSC::run");
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:951:16 drop");
                let v = self.v.clone();
                let mut l = self.log.borrow_mut();
                l.push(v);
            }
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let v: Vec<String> = Vec::new();
        let log = std::cell::RefCell::new(v);
        Gd { v: a, log: &log };
        let g = Gd { v: b, log: &log };
        let first = {
            let l = log.borrow();
            l[0].clone()
        };
        sink_string(first);
        let _ = &g;
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:973:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:984:8 ctrl_2_field");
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
            let _a = p("fixture.rs:996:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1017:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1028:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1049:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1054:8 ctrl_2_ref");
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
            let _a = p("fixture.rs:1066:12 drop");
            let v = self.v.clone();
            let mut l = self.log.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let v: Vec<String> = Vec::new();
    let log = std::cell::RefCell::new(v);
    Gd { v: a, log: &log };
    let g = Gd { v: b, log: &log };
    let first = {
        let l = log.borrow();
        l[0].clone()
    };
    sink_string(first);
    let _ = &g;
}
