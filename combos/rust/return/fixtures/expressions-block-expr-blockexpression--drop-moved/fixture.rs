use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:20:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:26:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:37:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:45:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    ctx_res = r;
    let _ = &c;
    ctx_res
}

pub fn flow_moved_into_call_call() {
    let _a = p("fixture.rs:61:8 flow_moved_into_call_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_moved_into_call_generic() {
    let _a = p("fixture.rs:68:8 flow_moved_into_call_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:75:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:81:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:87:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:98:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:106:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    ctx_res = r;
    let _ = &c;
    ctx_res
}

pub fn flow_moved_into_call_file() {
    let _a = p("fixture.rs:122:8 flow_moved_into_call_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_moved_into_call_pkg() {
    let _a = p("fixture.rs:129:8 flow_moved_into_call_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_moved_into_call_closure() {
    let _a = p("fixture.rs:136:8 flow_moved_into_call_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:139:18 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:144:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:150:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:161:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:169:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: 30, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        ctx_res = r;
        let _ = &c;
        ctx_res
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
        let _a = p("fixture.rs:195:8 CtxImplI::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:200:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:206:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:217:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:225:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: 30, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        ctx_res = r;
        let _ = &c;
        ctx_res
    }
}

pub fn flow_moved_into_call_iface() {
    let _a = p("fixture.rs:242:8 flow_moved_into_call_iface");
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
        let _a = p("fixture.rs:255:8 CtxBoxI::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:260:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:266:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:277:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:285:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: ctx_src, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: 30, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        ctx_res = r;
        let _ = &c;
        self.f = ctx_res;
    }
}

pub fn flow_moved_into_call_field() {
    let _a = p("fixture.rs:302:8 flow_moved_into_call_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:311:8 ctx_elem_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:316:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:322:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:333:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:341:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    ctx_res = r;
    let _ = &c;
    [ctx_res]
}

pub fn flow_moved_into_call_elem() {
    let _a = p("fixture.rs:357:8 flow_moved_into_call_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:365:8 ctx_out_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:370:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:376:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:387:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:395:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: ctx_src, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: 30, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    ctx_res = r;
    let _ = &c;
    *ctx_o = ctx_res;
}

pub fn flow_moved_into_call_ref() {
    let _a = p("fixture.rs:411:8 flow_moved_into_call_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:420:8 ctx_call_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:425:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:431:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:442:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:450:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    ctx_res = r;
    let _ = &c;
    ctx_res
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:466:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:473:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:480:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:486:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:492:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:503:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:511:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    ctx_res = r;
    let _ = &c;
    ctx_res
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:527:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:534:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:541:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:544:18 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:549:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:555:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:566:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:574:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: 10, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        ctx_res = r;
        let _ = &c;
        ctx_res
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
        let _a = p("fixture.rs:600:8 CtxImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:605:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:611:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:622:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:630:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: 10, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        ctx_res = r;
        let _ = &c;
        ctx_res
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:647:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:660:8 CtxBoxC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:665:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:671:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:682:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        
        fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
            let _a = p("fixture.rs:690:12 fl_consume");
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a = Gd { v: 10, log: &log };
        let b = Gd { v: 20, log: &log };
        let c = Gd { v: ctx_src, log: &log };
        fl_consume(a);
        std::mem::drop(b);
        let r = log.take();
        ctx_res = r;
        let _ = &c;
        self.f = ctx_res;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:707:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:716:8 ctx_elem_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
    ctx_res = r;
    let _ = &c;
    [ctx_res]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:762:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:770:8 ctx_out_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:775:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:781:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:792:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    
    fn fl_consume<T: Acc>(_v: Gd<'_, T>) {
        let _a = p("fixture.rs:800:8 fl_consume");
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a = Gd { v: 10, log: &log };
    let b = Gd { v: 20, log: &log };
    let c = Gd { v: ctx_src, log: &log };
    fl_consume(a);
    std::mem::drop(b);
    let r = log.take();
    ctx_res = r;
    let _ = &c;
    *ctx_o = ctx_res;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:816:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
