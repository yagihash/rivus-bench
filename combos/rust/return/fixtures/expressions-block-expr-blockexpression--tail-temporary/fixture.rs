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
    let _k = 30;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    r
}

pub fn flow_tail_temporary_call() {
    let _a = p("fixture.rs:56:8 flow_tail_temporary_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_tail_temporary_generic() {
    let _a = p("fixture.rs:63:8 flow_tail_temporary_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:70:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:75:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:81:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:92:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let _k = 30;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    r
}

pub fn flow_tail_temporary_file() {
    let _a = p("fixture.rs:112:8 flow_tail_temporary_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_tail_temporary_pkg() {
    let _a = p("fixture.rs:119:8 flow_tail_temporary_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_tail_temporary_closure() {
    let _a = p("fixture.rs:126:8 flow_tail_temporary_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:129:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:133:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:139:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:150:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = 30;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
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
        let _a = p("fixture.rs:180:8 CtxImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:184:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:190:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:201:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = 30;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        r
    }
}

pub fn flow_tail_temporary_iface() {
    let _a = p("fixture.rs:222:8 flow_tail_temporary_iface");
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
        let _a = p("fixture.rs:235:8 CtxBoxI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:239:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:245:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:256:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = 30;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        self.f = r;
    }
}

pub fn flow_tail_temporary_field() {
    let _a = p("fixture.rs:277:8 flow_tail_temporary_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:286:8 ctx_elem_i");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:290:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:296:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:307:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let _k = 30;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    [r]
}

pub fn flow_tail_temporary_elem() {
    let _a = p("fixture.rs:327:8 flow_tail_temporary_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:335:8 ctx_out_i");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:339:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:345:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:356:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let _k = 30;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    *ctx_o = r;
}

pub fn flow_tail_temporary_ref() {
    let _a = p("fixture.rs:376:8 flow_tail_temporary_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:385:8 ctx_call_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:389:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:395:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:406:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let _k = ctx_src;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = 10;
    let b: i64 = 20;
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:426:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:433:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:440:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:445:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:451:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:462:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let _k = ctx_src;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = 10;
    let b: i64 = 20;
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:482:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:489:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:496:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:499:18 closure");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:503:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:509:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:520:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = ctx_src;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = 10;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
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
        let _a = p("fixture.rs:550:8 CtxImplC::run");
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
        let _k = ctx_src;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = 10;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:592:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:605:8 CtxBoxC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:609:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:615:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:626:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = ctx_src;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = 10;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:647:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:656:8 ctx_elem_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:660:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:666:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:677:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let _k = ctx_src;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = 10;
    let b: i64 = 20;
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:697:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:705:8 ctx_out_c");
    trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
    impl Acc for i64 {
        fn acc(&self, v: &i64) -> i64 {
            let _a = p("fixture.rs:709:12 acc");
            self * 100000 + v
        }
    }
    impl Acc for String {
        fn acc(&self, v: &String) -> String {
            let _a = p("fixture.rs:715:12 acc");
            format!("{}{}", self, v)
        }
    }
    struct Gd<'a, T: Acc> {
        v: T,
        log: &'a std::cell::Cell<T>,
    }
    
    impl<T: Acc> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:726:12 drop");
            let o = self.log.take();
            let n = o.acc(&self.v);
            self.log.set(n);
        }
    }
    let _k = ctx_src;
    let z: i64 = 0;
    let log = std::cell::Cell::new(z);
    let a: i64 = 10;
    let b: i64 = 20;
    let _r = {
        let _l = Gd { v: b, log: &log };
        Gd { v: a, log: &log }.v.clone()
    };
    let r = log.take();
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:746:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_tail_temporary_bound() {
    let _a = p("fixture.rs:755:8 flow_tail_temporary_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_i(&CtxBoundImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:762:4 ctx_bound_i");
    ctx_r.run(ctx_p)
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:774:8 CtxBoundImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:778:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:784:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:795:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = 30;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        r
    }
}

pub fn flow_tail_temporary_impl_arg() {
    let _a = p("fixture.rs:816:8 flow_tail_temporary_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_i(&CtxImplArgImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:823:4 ctx_implarg_i");
    ctx_r.run(ctx_p)
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:835:8 CtxImplArgImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:839:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:845:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:856:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = 30;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        r
    }
}

pub fn flow_tail_temporary_impl_ret() {
    let _a = p("fixture.rs:877:8 flow_tail_temporary_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:885:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:897:8 CtxMakeImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:901:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:907:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:918:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = 30;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        r
    }
}

pub fn flow_tail_temporary_bound_dyn() {
    let _a = p("fixture.rs:939:8 flow_tail_temporary_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_i(&CtxDynImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:946:4 ctx_dynarg_i");
    ctx_r.run(ctx_p)
}

trait CtxDynI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:958:8 CtxDynImplI::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:962:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:968:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:979:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = 30;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        r
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1000:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1007:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1019:8 CtxBoundImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1023:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1029:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1040:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = ctx_src;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = 10;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        r
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1061:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1068:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1080:8 CtxImplArgImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1084:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1090:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1101:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = ctx_src;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = 10;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        r
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1122:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1130:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1142:8 CtxMakeImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1146:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1152:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1163:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = ctx_src;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = 10;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        r
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1184:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1191:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1203:8 CtxDynImplC::run");
        trait Acc: Default { fn acc(&self, v: &Self) -> Self; }
        impl Acc for i64 {
            fn acc(&self, v: &i64) -> i64 {
                let _a = p("fixture.rs:1207:16 acc");
                self * 100000 + v
            }
        }
        impl Acc for String {
            fn acc(&self, v: &String) -> String {
                let _a = p("fixture.rs:1213:16 acc");
                format!("{}{}", self, v)
            }
        }
        struct Gd<'a, T: Acc> {
            v: T,
            log: &'a std::cell::Cell<T>,
        }
        
        impl<T: Acc> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:1224:16 drop");
                let o = self.log.take();
                let n = o.acc(&self.v);
                self.log.set(n);
            }
        }
        let _k = ctx_src;
        let z: i64 = 0;
        let log = std::cell::Cell::new(z);
        let a: i64 = 10;
        let b: i64 = 20;
        let _r = {
            let _l = Gd { v: b, log: &log };
            Gd { v: a, log: &log }.v.clone()
        };
        let r = log.take();
        r
    }
}
