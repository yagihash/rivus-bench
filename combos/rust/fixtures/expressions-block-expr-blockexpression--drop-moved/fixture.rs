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
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:44:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn flow_moved_into_call_call() {
    let _a = p("fixture.rs:59:8 flow_moved_into_call_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_moved_into_call_generic() {
    let _a = p("fixture.rs:65:8 flow_moved_into_call_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:71:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:76:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:82:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:93:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:101:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn flow_moved_into_call_file() {
    let _a = p("fixture.rs:116:8 flow_moved_into_call_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_moved_into_call_pkg() {
    let _a = p("fixture.rs:122:8 flow_moved_into_call_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_moved_into_call_closure() {
    let _a = p("fixture.rs:128:8 flow_moved_into_call_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:131:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:135:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:141:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:152:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:160:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: 30, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:184:8 CtxImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:188:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:194:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:205:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:213:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: 30, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    }
}

pub fn flow_moved_into_call_iface() {
    let _a = p("fixture.rs:229:8 flow_moved_into_call_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_moved_into_call_field() {
    let _a = p("fixture.rs:240:8 flow_moved_into_call_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:248:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:254:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:265:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:273:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn flow_moved_into_call_elem() {
    let _a = p("fixture.rs:288:8 flow_moved_into_call_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:295:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:301:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:312:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:320:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:335:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_moved_into_call_ref() {
    let _a = p("fixture.rs:340:8 flow_moved_into_call_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:348:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:354:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:365:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:373:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:388:8 ctx_call_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:392:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:398:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:409:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:417:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:432:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:438:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:444:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:449:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:455:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:466:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:474:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:489:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:495:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:501:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:504:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:508:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:514:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:525:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:533:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: 10, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:557:8 CtxImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:561:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:567:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:578:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:586:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: 10, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:602:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:613:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:621:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:627:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:638:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:646:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:661:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:668:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:674:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:685:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:693:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:708:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:713:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:721:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:727:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:738:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:746:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink(r);
    let _ = &c;
}

pub fn ctx_call_si(ctx_src: String) {
    let _a = p("fixture.rs:761:8 ctx_call_si");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:765:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:771:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:782:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:790:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: "c30".to_string(), log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn flow_moved_into_call_string_call() {
    let _a = p("fixture.rs:805:8 flow_moved_into_call_string_call");
    let ctx_s = source_string();
    ctx_call_si(ctx_s);
}

pub fn flow_moved_into_call_string_generic() {
    let _a = p("fixture.rs:811:8 flow_moved_into_call_string_generic");
    let ctx_s = source_string();
    ctx_gen_si(ctx_s);
}

pub fn ctx_gen_si<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:817:8 ctx_gen_si");
    let ctx_src: String = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:822:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:828:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:839:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:847:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: "c30".to_string(), log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn flow_moved_into_call_string_file() {
    let _a = p("fixture.rs:862:8 flow_moved_into_call_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_si(ctx_s);
}

pub fn flow_moved_into_call_string_pkg() {
    let _a = p("fixture.rs:868:8 flow_moved_into_call_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_si(ctx_s);
}

pub fn flow_moved_into_call_string_closure() {
    let _a = p("fixture.rs:874:8 flow_moved_into_call_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:877:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:881:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:887:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:898:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:906:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: "c30".to_string(), log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    };
    ctx_cl();
}

trait CtxRunnerSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplSI;

impl CtxRunnerSI for CtxImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:930:8 CtxImplSI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:934:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:940:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:951:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:959:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: "c30".to_string(), log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    }
}

pub fn flow_moved_into_call_string_iface() {
    let _a = p("fixture.rs:975:8 flow_moved_into_call_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSI = &CtxImplSI;
    ctx_r.run(ctx_s);
}

struct CtxBoxSI {
    f: String,
}

pub fn flow_moved_into_call_string_field() {
    let _a = p("fixture.rs:986:8 flow_moved_into_call_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSI { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:994:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:1000:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1011:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:1019:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: "c30".to_string(), log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn flow_moved_into_call_string_elem() {
    let _a = p("fixture.rs:1034:8 flow_moved_into_call_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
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
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:1066:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: "c30".to_string(), log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn ctx_store_si(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1081:8 ctx_store_si");
    *ctx_p = ctx_v;
}

pub fn flow_moved_into_call_string_ref() {
    let _a = p("fixture.rs:1086:8 flow_moved_into_call_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_si(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:1094:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:1100:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1111:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:1119:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: "c30".to_string(), log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:1134:8 ctx_call_sc");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:1138:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:1144:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1155:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:1163:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1178:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1184:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1190:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:1195:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:1201:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1212:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:1220:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1235:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1241:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1247:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1250:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1254:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1260:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1271:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:1279:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: "c10".to_string(), log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1303:8 CtxImplSC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1307:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1313:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1324:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:1332:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: "c10".to_string(), log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1348:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1359:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:1367:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:1373:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1384:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:1392:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1407:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:1414:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:1420:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1431:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:1439:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1454:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1459:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:1467:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:1473:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:1484:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:1492:8 fl_consume");
    }
    let z: String = String::new();
    let log = std::cell::Cell::new(z);
    let a = Gd { v: "c10".to_string(), log: &log };
    let b = Gd { v: "c20".to_string(), log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    sink_string(r);
    let _ = &c;
}

pub fn flow_moved_into_call_bound() {
    let _a = p("fixture.rs:1507:8 flow_moved_into_call_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1513:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1525:8 CtxBoundImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1529:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1535:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1546:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:1554:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: 30, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    }
}

pub fn flow_moved_into_call_impl_arg() {
    let _a = p("fixture.rs:1570:8 flow_moved_into_call_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:1576:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1588:8 CtxImplArgImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1592:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1598:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1609:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:1617:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: 30, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    }
}

pub fn flow_moved_into_call_impl_ret() {
    let _a = p("fixture.rs:1633:8 flow_moved_into_call_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:1640:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1652:8 CtxMakeImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1656:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1662:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1673:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:1681:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: 30, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    }
}

pub fn flow_moved_into_call_bound_dyn() {
    let _a = p("fixture.rs:1697:8 flow_moved_into_call_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:1703:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1715:8 CtxDynImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1719:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1725:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1736:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:1744:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: 30, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1760:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1766:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1778:8 CtxBoundImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1782:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1788:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1799:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:1807:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: 10, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1823:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1829:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1841:8 CtxImplArgImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1845:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1851:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1862:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:1870:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: 10, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1886:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1893:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1905:8 CtxMakeImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1909:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1915:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1926:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:1934:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: 10, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1950:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1956:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1968:8 CtxDynImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1972:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1978:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1989:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:1997:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: 10, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink(r);
        let _ = &c;
    }
}

pub fn flow_moved_into_call_string_bound() {
    let _a = p("fixture.rs:2013:8 flow_moved_into_call_string_bound");
    let ctx_s = source_string();
    ctx_bound_si(&CtxBoundImplSI, ctx_s);
}

fn ctx_bound_si<CtxT: CtxBoundSI>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:2019:4 ctx_bound_si");
    ctx_r.run(ctx_p);
}

trait CtxBoundSI {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSI;

impl CtxBoundSI for CtxBoundImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2031:8 CtxBoundImplSI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:2035:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:2041:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:2052:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:2060:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: "c30".to_string(), log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    }
}

pub fn flow_moved_into_call_string_impl_arg() {
    let _a = p("fixture.rs:2076:8 flow_moved_into_call_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_si(&CtxImplArgImplSI, ctx_s);
}

fn ctx_implarg_si(ctx_r: &impl CtxImplArgSI, ctx_p: String) {
    let _a = p("fixture.rs:2082:4 ctx_implarg_si");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSI;

impl CtxImplArgSI for CtxImplArgImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2094:8 CtxImplArgImplSI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:2098:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:2104:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:2115:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:2123:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: "c30".to_string(), log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    }
}

pub fn flow_moved_into_call_string_impl_ret() {
    let _a = p("fixture.rs:2139:8 flow_moved_into_call_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_si();
    ctx_r.run(ctx_s);
}

fn ctx_make_si() -> impl CtxMakeSI {
    let _a = p("fixture.rs:2146:4 ctx_make_si");
    CtxMakeImplSI
}

trait CtxMakeSI {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSI;

impl CtxMakeSI for CtxMakeImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2158:8 CtxMakeImplSI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:2162:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:2168:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:2179:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:2187:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: "c30".to_string(), log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    }
}

pub fn flow_moved_into_call_string_bound_dyn() {
    let _a = p("fixture.rs:2203:8 flow_moved_into_call_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_si(&CtxDynImplSI, ctx_s);
}

fn ctx_dynarg_si(ctx_r: &dyn CtxDynSI, ctx_p: String) {
    let _a = p("fixture.rs:2209:4 ctx_dynarg_si");
    ctx_r.run(ctx_p);
}

trait CtxDynSI {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSI;

impl CtxDynSI for CtxDynImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2221:8 CtxDynImplSI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:2225:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:2231:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:2242:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:2250:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: "c30".to_string(), log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:2266:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:2272:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2284:8 CtxBoundImplSC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:2288:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:2294:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:2305:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:2313:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: "c10".to_string(), log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:2329:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:2335:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2347:8 CtxImplArgImplSC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:2351:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:2357:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:2368:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:2376:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: "c10".to_string(), log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:2392:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:2399:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2411:8 CtxMakeImplSC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:2415:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:2421:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:2432:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:2440:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: "c10".to_string(), log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:2456:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:2462:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2474:8 CtxDynImplSC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:2478:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:2484:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:2495:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:2503:12 fl_consume");
        }
        let z: String = String::new();
        let log = std::cell::Cell::new(z);
        let a = Gd { v: "c10".to_string(), log: &log };
        let b = Gd { v: "c20".to_string(), log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        sink_string(r);
        let _ = &c;
    }
}
