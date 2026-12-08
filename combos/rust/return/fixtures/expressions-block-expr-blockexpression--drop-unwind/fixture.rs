use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:17:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:23:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:34:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: 20, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:44:46 closure");
        let _g = Gd { v: ctx_src, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    ctx_res
}

pub fn flow_unwind_call() {
    let _a = p("fixture.rs:56:8 flow_unwind_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_unwind_generic() {
    let _a = p("fixture.rs:63:8 flow_unwind_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:70:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: 20, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:103:46 closure");
        let _g = Gd { v: ctx_src, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    ctx_res
}

pub fn flow_unwind_closure() {
    let _a = p("fixture.rs:115:8 flow_unwind_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:118:18 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:123:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:129:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:140:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let b = Gd { v: 20, log: &log };
        let risky = std::panic::AssertUnwindSafe(|| {
            let _a = p("fixture.rs:150:50 closure");
            let _g = Gd { v: ctx_src, log: &log };
            panic!("unwinding");
        });
        let _ = std::panic::catch_unwind(risky);
        let r = log.take();
        ctx_res = r;
        let _ = &b;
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
        let _a = p("fixture.rs:172:8 CtxImplI::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:177:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:183:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:194:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let b = Gd { v: 20, log: &log };
        let risky = std::panic::AssertUnwindSafe(|| {
            let _a = p("fixture.rs:204:50 closure");
            let _g = Gd { v: ctx_src, log: &log };
            panic!("unwinding");
        });
        let _ = std::panic::catch_unwind(risky);
        let r = log.take();
        ctx_res = r;
        let _ = &b;
        ctx_res
    }
}

pub fn flow_unwind_iface() {
    let _a = p("fixture.rs:217:8 flow_unwind_iface");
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
        let _a = p("fixture.rs:230:8 CtxBoxI::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:235:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:241:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:252:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let b = Gd { v: 20, log: &log };
        let risky = std::panic::AssertUnwindSafe(|| {
            let _a = p("fixture.rs:262:50 closure");
            let _g = Gd { v: ctx_src, log: &log };
            panic!("unwinding");
        });
        let _ = std::panic::catch_unwind(risky);
        let r = log.take();
        ctx_res = r;
        let _ = &b;
        self.f = ctx_res;
    }
}

pub fn flow_unwind_field() {
    let _a = p("fixture.rs:275:8 flow_unwind_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:284:8 ctx_elem_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:289:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:295:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:306:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: 20, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:316:46 closure");
        let _g = Gd { v: ctx_src, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    [ctx_res]
}

pub fn flow_unwind_elem() {
    let _a = p("fixture.rs:328:8 flow_unwind_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:336:8 ctx_out_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:341:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:347:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:358:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: 20, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:368:46 closure");
        let _g = Gd { v: ctx_src, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    *ctx_o = ctx_res;
}

pub fn flow_unwind_ref() {
    let _a = p("fixture.rs:380:8 flow_unwind_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:389:8 ctx_call_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:394:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:400:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:411:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: ctx_src, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:421:46 closure");
        let _g = Gd { v: 10, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    ctx_res
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:433:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:440:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:447:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:453:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:459:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:470:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: ctx_src, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:480:46 closure");
        let _g = Gd { v: 10, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    ctx_res
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:492:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:495:18 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:500:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:506:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:517:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let b = Gd { v: ctx_src, log: &log };
        let risky = std::panic::AssertUnwindSafe(|| {
            let _a = p("fixture.rs:527:50 closure");
            let _g = Gd { v: 10, log: &log };
            panic!("unwinding");
        });
        let _ = std::panic::catch_unwind(risky);
        let r = log.take();
        ctx_res = r;
        let _ = &b;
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
        let _a = p("fixture.rs:549:8 CtxImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:554:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:560:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:571:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let b = Gd { v: ctx_src, log: &log };
        let risky = std::panic::AssertUnwindSafe(|| {
            let _a = p("fixture.rs:581:50 closure");
            let _g = Gd { v: 10, log: &log };
            panic!("unwinding");
        });
        let _ = std::panic::catch_unwind(risky);
        let r = log.take();
        ctx_res = r;
        let _ = &b;
        ctx_res
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:594:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:607:8 CtxBoxC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:612:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:618:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:629:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let b = Gd { v: ctx_src, log: &log };
        let risky = std::panic::AssertUnwindSafe(|| {
            let _a = p("fixture.rs:639:50 closure");
            let _g = Gd { v: 10, log: &log };
            panic!("unwinding");
        });
        let _ = std::panic::catch_unwind(risky);
        let r = log.take();
        ctx_res = r;
        let _ = &b;
        self.f = ctx_res;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:652:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:661:8 ctx_elem_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:666:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:672:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:683:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: ctx_src, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:693:46 closure");
        let _g = Gd { v: 10, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    [ctx_res]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:705:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:713:8 ctx_out_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:718:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:724:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:735:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let b = Gd { v: ctx_src, log: &log };
    let risky = std::panic::AssertUnwindSafe(|| {
        let _a = p("fixture.rs:745:46 closure");
        let _g = Gd { v: 10, log: &log };
        panic!("unwinding");
    });
    let _ = std::panic::catch_unwind(risky);
    let r = log.take();
    ctx_res = r;
    let _ = &b;
    *ctx_o = ctx_res;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:757:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
