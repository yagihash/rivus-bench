use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_call_i(ctx_src: i64) {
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
    sink(if crate::rt::d() { first } else { second });
}

pub fn flow_drop_old_call() {
    let _a = p("fixture.rs:44:8 flow_drop_old_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_drop_old_generic() {
    let _a = p("fixture.rs:50:8 flow_drop_old_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:56:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:62:12 drop");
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

pub fn flow_drop_old_file() {
    let _a = p("fixture.rs:86:8 flow_drop_old_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_drop_old_pkg() {
    let _a = p("fixture.rs:92:8 flow_drop_old_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_drop_old_closure() {
    let _a = p("fixture.rs:98:8 flow_drop_old_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:101:18 closure");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:106:16 drop");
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
        let _a = p("fixture.rs:139:8 CtxImplI::run");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:144:16 drop");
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
    let _a = p("fixture.rs:169:8 flow_drop_old_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_drop_old_field() {
    let _a = p("fixture.rs:180:8 flow_drop_old_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:189:12 drop");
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
    let _a = p("fixture.rs:213:8 flow_drop_old_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:221:12 drop");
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
    let _a = p("fixture.rs:245:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_drop_old_ref() {
    let _a = p("fixture.rs:250:8 flow_drop_old_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:259:12 drop");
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
    let _a = p("fixture.rs:283:8 ctx_call_c");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:288:12 drop");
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
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:330:12 drop");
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
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:374:16 drop");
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
        let _a = p("fixture.rs:407:8 CtxImplC::run");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:412:16 drop");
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
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:457:12 drop");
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
    let _a = p("fixture.rs:481:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:489:12 drop");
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
    let _a = p("fixture.rs:513:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:518:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:527:12 drop");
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

pub fn ctx_call_si(ctx_src: String) {
    let _a = p("fixture.rs:551:8 ctx_call_si");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:556:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    let v: Vec<String> = Vec::new();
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
    sink_string(if crate::rt::d() { first } else { second });
}

pub fn flow_drop_old_string_call() {
    let _a = p("fixture.rs:580:8 flow_drop_old_string_call");
    let ctx_s = source_string();
    ctx_call_si(ctx_s);
}

pub fn flow_drop_old_string_generic() {
    let _a = p("fixture.rs:586:8 flow_drop_old_string_generic");
    let ctx_s = source_string();
    ctx_gen_si(ctx_s);
}

pub fn ctx_gen_si<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:592:8 ctx_gen_si");
    let ctx_src: String = ctx_p.into();
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:598:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    let v: Vec<String> = Vec::new();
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
    sink_string(if crate::rt::d() { first } else { second });
}

pub fn flow_drop_old_string_file() {
    let _a = p("fixture.rs:622:8 flow_drop_old_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_si(ctx_s);
}

pub fn flow_drop_old_string_pkg() {
    let _a = p("fixture.rs:628:8 flow_drop_old_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_si(ctx_s);
}

pub fn flow_drop_old_string_closure() {
    let _a = p("fixture.rs:634:8 flow_drop_old_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:637:18 closure");
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:642:16 drop");
                let v = self.0.clone();
                let mut l = self.1.borrow_mut();
                l.push(v);
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let _k = "c30".to_string();
        let v: Vec<String> = Vec::new();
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
        sink_string(if crate::rt::d() { first } else { second });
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
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:680:16 drop");
                let v = self.0.clone();
                let mut l = self.1.borrow_mut();
                l.push(v);
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let _k = "c30".to_string();
        let v: Vec<String> = Vec::new();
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
        sink_string(if crate::rt::d() { first } else { second });
    }
}

pub fn flow_drop_old_string_iface() {
    let _a = p("fixture.rs:705:8 flow_drop_old_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSI = &CtxImplSI;
    ctx_r.run(ctx_s);
}

struct CtxBoxSI {
    f: String,
}

pub fn flow_drop_old_string_field() {
    let _a = p("fixture.rs:716:8 flow_drop_old_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSI { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:725:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    let v: Vec<String> = Vec::new();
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
    sink_string(if crate::rt::d() { first } else { second });
}

pub fn flow_drop_old_string_elem() {
    let _a = p("fixture.rs:749:8 flow_drop_old_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:757:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    let v: Vec<String> = Vec::new();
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
    sink_string(if crate::rt::d() { first } else { second });
}

pub fn ctx_store_si(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:781:8 ctx_store_si");
    *ctx_p = ctx_v;
}

pub fn flow_drop_old_string_ref() {
    let _a = p("fixture.rs:786:8 flow_drop_old_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_si(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:795:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let _k = "c30".to_string();
    let v: Vec<String> = Vec::new();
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
    sink_string(if crate::rt::d() { first } else { second });
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:819:8 ctx_call_sc");
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:824:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = ctx_src;
    let v: Vec<String> = Vec::new();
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
    sink_string(if crate::rt::d() { first } else { second });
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
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:866:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = ctx_src;
    let v: Vec<String> = Vec::new();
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
    sink_string(if crate::rt::d() { first } else { second });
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
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:910:16 drop");
                let v = self.0.clone();
                let mut l = self.1.borrow_mut();
                l.push(v);
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let _k = ctx_src;
        let v: Vec<String> = Vec::new();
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
        sink_string(if crate::rt::d() { first } else { second });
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
        struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
        
        impl<T: Clone> Drop for OvD<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:948:16 drop");
                let v = self.0.clone();
                let mut l = self.1.borrow_mut();
                l.push(v);
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let _k = ctx_src;
        let v: Vec<String> = Vec::new();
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
        sink_string(if crate::rt::d() { first } else { second });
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
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:993:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = ctx_src;
    let v: Vec<String> = Vec::new();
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
    sink_string(if crate::rt::d() { first } else { second });
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1017:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1025:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = ctx_src;
    let v: Vec<String> = Vec::new();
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
    sink_string(if crate::rt::d() { first } else { second });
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
    struct OvD<'a, T: Clone>(T, &'a std::cell::RefCell<Vec<T>>);
    
    impl<T: Clone> Drop for OvD<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1063:12 drop");
            let v = self.0.clone();
            let mut l = self.1.borrow_mut();
            l.push(v);
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let _k = ctx_src;
    let v: Vec<String> = Vec::new();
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
    sink_string(if crate::rt::d() { first } else { second });
}
