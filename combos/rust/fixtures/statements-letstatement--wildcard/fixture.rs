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
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:19:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:25:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:36:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn flow_drop_at_once_call() {
    let _a = p("fixture.rs:52:8 flow_drop_at_once_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_drop_at_once_generic() {
    let _a = p("fixture.rs:58:8 flow_drop_at_once_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:64:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:69:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:75:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:86:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn flow_drop_at_once_file() {
    let _a = p("fixture.rs:102:8 flow_drop_at_once_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_drop_at_once_pkg() {
    let _a = p("fixture.rs:108:8 flow_drop_at_once_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_drop_at_once_closure() {
    let _a = p("fixture.rs:114:8 flow_drop_at_once_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:117:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:121:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:127:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:138:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let r = log.take();
        sink(r);
        let _ = &b;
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
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:167:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:173:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:184:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let r = log.take();
        sink(r);
        let _ = &b;
    }
}

pub fn flow_drop_at_once_iface() {
    let _a = p("fixture.rs:201:8 flow_drop_at_once_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_drop_at_once_field() {
    let _a = p("fixture.rs:212:8 flow_drop_at_once_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:220:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:226:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:237:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn flow_drop_at_once_elem() {
    let _a = p("fixture.rs:253:8 flow_drop_at_once_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:260:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:266:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:277:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:293:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_drop_at_once_ref() {
    let _a = p("fixture.rs:298:8 flow_drop_at_once_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:306:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:312:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:323:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:339:8 ctx_call_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:343:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:349:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:360:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: 10, log: &log };
    let b = Gd { v: ctx_src, log: &log };
    let r = log.take();
    sink(r);
    let _ = &b;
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
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:393:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:399:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:410:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: 10, log: &log };
    let b = Gd { v: ctx_src, log: &log };
    let r = log.take();
    sink(r);
    let _ = &b;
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
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:445:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:451:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:462:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: 10, log: &log };
        let b = Gd { v: ctx_src, log: &log };
        let r = log.take();
        sink(r);
        let _ = &b;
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
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:491:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:497:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:508:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: 10, log: &log };
        let b = Gd { v: ctx_src, log: &log };
        let r = log.take();
        sink(r);
        let _ = &b;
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
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:544:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:550:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:561:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: 10, log: &log };
    let b = Gd { v: ctx_src, log: &log };
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:577:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:584:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:590:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:601:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: 10, log: &log };
    let b = Gd { v: ctx_src, log: &log };
    let r = log.take();
    sink(r);
    let _ = &b;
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
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:630:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:636:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:647:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: 10, log: &log };
    let b = Gd { v: ctx_src, log: &log };
    let r = log.take();
    sink(r);
    let _ = &b;
}

pub fn ctx_call_si(ctx_src: String) {
    let _a = p("fixture.rs:663:8 ctx_call_si");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:667:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:673:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:684:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: ctx_src, log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn flow_drop_at_once_string_call() {
    let _a = p("fixture.rs:700:8 flow_drop_at_once_string_call");
    let ctx_s = source_string();
    ctx_call_si(ctx_s);
}

pub fn flow_drop_at_once_string_generic() {
    let _a = p("fixture.rs:706:8 flow_drop_at_once_string_generic");
    let ctx_s = source_string();
    ctx_gen_si(ctx_s);
}

pub fn ctx_gen_si<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:712:8 ctx_gen_si");
    let ctx_src: String = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:717:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:723:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:734:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: ctx_src, log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn flow_drop_at_once_string_file() {
    let _a = p("fixture.rs:750:8 flow_drop_at_once_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_si(ctx_s);
}

pub fn flow_drop_at_once_string_pkg() {
    let _a = p("fixture.rs:756:8 flow_drop_at_once_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_si(ctx_s);
}

pub fn flow_drop_at_once_string_closure() {
    let _a = p("fixture.rs:762:8 flow_drop_at_once_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:765:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:769:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:775:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:786:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: ctx_src, log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let r = log.take();
        sink_string(r);
        let _ = &b;
    };
    ctx_cl();
}

trait CtxRunnerSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplSI;

impl CtxRunnerSI for CtxImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:811:8 CtxImplSI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:815:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:821:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:832:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: ctx_src, log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let r = log.take();
        sink_string(r);
        let _ = &b;
    }
}

pub fn flow_drop_at_once_string_iface() {
    let _a = p("fixture.rs:849:8 flow_drop_at_once_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSI = &CtxImplSI;
    ctx_r.run(ctx_s);
}

struct CtxBoxSI {
    f: String,
}

pub fn flow_drop_at_once_string_field() {
    let _a = p("fixture.rs:860:8 flow_drop_at_once_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSI { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:868:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:874:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:885:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: ctx_src, log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn flow_drop_at_once_string_elem() {
    let _a = p("fixture.rs:901:8 flow_drop_at_once_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:908:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:914:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:925:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: ctx_src, log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn ctx_store_si(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:941:8 ctx_store_si");
    *ctx_p = ctx_v;
}

pub fn flow_drop_at_once_string_ref() {
    let _a = p("fixture.rs:946:8 flow_drop_at_once_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_si(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:954:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:960:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:971:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: ctx_src, log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:987:8 ctx_call_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:991:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:997:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1008:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: ctx_src, log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1024:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1030:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1036:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:1041:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:1047:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1058:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: ctx_src, log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1074:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1080:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1086:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1089:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1093:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1099:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1110:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: "c10".to_string(), log: &log };
        let b = Gd { v: ctx_src, log: &log };
        let r = log.take();
        sink_string(r);
        let _ = &b;
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1135:8 CtxImplSC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1139:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1145:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1156:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: "c10".to_string(), log: &log };
        let b = Gd { v: ctx_src, log: &log };
        let r = log.take();
        sink_string(r);
        let _ = &b;
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1173:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1184:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:1192:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:1198:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1209:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: ctx_src, log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1225:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:1232:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:1238:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1249:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: ctx_src, log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1265:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1270:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:1278:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:1284:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1295:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let _ = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: ctx_src, log: &log };
    let r = log.take();
    sink_string(r);
    let _ = &b;
}

pub fn flow_drop_at_once_bound() {
    let _a = p("fixture.rs:1311:8 flow_drop_at_once_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1317:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1329:8 CtxBoundImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1333:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1339:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1350:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let r = log.take();
        sink(r);
        let _ = &b;
    }
}

pub fn flow_drop_at_once_impl_arg() {
    let _a = p("fixture.rs:1367:8 flow_drop_at_once_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:1373:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1385:8 CtxImplArgImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1389:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1395:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1406:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let r = log.take();
        sink(r);
        let _ = &b;
    }
}

pub fn flow_drop_at_once_impl_ret() {
    let _a = p("fixture.rs:1423:8 flow_drop_at_once_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:1430:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1442:8 CtxMakeImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1446:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1452:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1463:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let r = log.take();
        sink(r);
        let _ = &b;
    }
}

pub fn flow_drop_at_once_bound_dyn() {
    let _a = p("fixture.rs:1480:8 flow_drop_at_once_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:1486:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1498:8 CtxDynImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1502:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1508:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1519:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let r = log.take();
        sink(r);
        let _ = &b;
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1536:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1542:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1554:8 CtxBoundImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1558:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1564:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1575:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: 10, log: &log };
        let b = Gd { v: ctx_src, log: &log };
        let r = log.take();
        sink(r);
        let _ = &b;
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1592:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1598:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1610:8 CtxImplArgImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1614:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1620:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1631:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: 10, log: &log };
        let b = Gd { v: ctx_src, log: &log };
        let r = log.take();
        sink(r);
        let _ = &b;
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1648:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1655:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1667:8 CtxMakeImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1671:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1677:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1688:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: 10, log: &log };
        let b = Gd { v: ctx_src, log: &log };
        let r = log.take();
        sink(r);
        let _ = &b;
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1705:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1711:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1723:8 CtxDynImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1727:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1733:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1744:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: 10, log: &log };
        let b = Gd { v: ctx_src, log: &log };
        let r = log.take();
        sink(r);
        let _ = &b;
    }
}

pub fn flow_drop_at_once_string_bound() {
    let _a = p("fixture.rs:1761:8 flow_drop_at_once_string_bound");
    let ctx_s = source_string();
    ctx_bound_si(&CtxBoundImplSI, ctx_s);
}

fn ctx_bound_si<CtxT: CtxBoundSI>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1767:4 ctx_bound_si");
    ctx_r.run(ctx_p);
}

trait CtxBoundSI {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSI;

impl CtxBoundSI for CtxBoundImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1779:8 CtxBoundImplSI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1783:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1789:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1800:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: ctx_src, log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let r = log.take();
        sink_string(r);
        let _ = &b;
    }
}

pub fn flow_drop_at_once_string_impl_arg() {
    let _a = p("fixture.rs:1817:8 flow_drop_at_once_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_si(&CtxImplArgImplSI, ctx_s);
}

fn ctx_implarg_si(ctx_r: &impl CtxImplArgSI, ctx_p: String) {
    let _a = p("fixture.rs:1823:4 ctx_implarg_si");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSI;

impl CtxImplArgSI for CtxImplArgImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1835:8 CtxImplArgImplSI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1839:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1845:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1856:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: ctx_src, log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let r = log.take();
        sink_string(r);
        let _ = &b;
    }
}

pub fn flow_drop_at_once_string_impl_ret() {
    let _a = p("fixture.rs:1873:8 flow_drop_at_once_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_si();
    ctx_r.run(ctx_s);
}

fn ctx_make_si() -> impl CtxMakeSI {
    let _a = p("fixture.rs:1880:4 ctx_make_si");
    CtxMakeImplSI
}

trait CtxMakeSI {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSI;

impl CtxMakeSI for CtxMakeImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1892:8 CtxMakeImplSI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1896:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1902:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1913:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: ctx_src, log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let r = log.take();
        sink_string(r);
        let _ = &b;
    }
}

pub fn flow_drop_at_once_string_bound_dyn() {
    let _a = p("fixture.rs:1930:8 flow_drop_at_once_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_si(&CtxDynImplSI, ctx_s);
}

fn ctx_dynarg_si(ctx_r: &dyn CtxDynSI, ctx_p: String) {
    let _a = p("fixture.rs:1936:4 ctx_dynarg_si");
    ctx_r.run(ctx_p);
}

trait CtxDynSI {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSI;

impl CtxDynSI for CtxDynImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1948:8 CtxDynImplSI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1952:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1958:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1969:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: ctx_src, log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let r = log.take();
        sink_string(r);
        let _ = &b;
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1986:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1992:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2004:8 CtxBoundImplSC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:2008:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:2014:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:2025:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: "c10".to_string(), log: &log };
        let b = Gd { v: ctx_src, log: &log };
        let r = log.take();
        sink_string(r);
        let _ = &b;
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:2042:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:2048:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2060:8 CtxImplArgImplSC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:2064:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:2070:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:2081:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: "c10".to_string(), log: &log };
        let b = Gd { v: ctx_src, log: &log };
        let r = log.take();
        sink_string(r);
        let _ = &b;
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:2098:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:2105:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2117:8 CtxMakeImplSC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:2121:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:2127:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:2138:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: "c10".to_string(), log: &log };
        let b = Gd { v: ctx_src, log: &log };
        let r = log.take();
        sink_string(r);
        let _ = &b;
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:2155:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:2161:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2173:8 CtxDynImplSC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:2177:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:2183:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:2194:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let _ = Gd { v: "c10".to_string(), log: &log };
        let b = Gd { v: ctx_src, log: &log };
        let r = log.take();
        sink_string(r);
        let _ = &b;
    }
}
