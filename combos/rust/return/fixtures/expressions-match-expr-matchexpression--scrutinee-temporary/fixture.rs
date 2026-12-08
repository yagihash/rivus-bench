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
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:24:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:33:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    ctx_res = r;
    let _ = &k;
    ctx_res
}

pub fn flow_after_arm_call() {
    let _a = p("fixture.rs:59:8 flow_after_arm_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_after_arm_generic() {
    let _a = p("fixture.rs:66:8 flow_after_arm_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:73:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:83:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:92:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    ctx_res = r;
    let _ = &k;
    ctx_res
}

pub fn flow_after_arm_file() {
    let _a = p("fixture.rs:118:8 flow_after_arm_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_after_arm_pkg() {
    let _a = p("fixture.rs:125:8 flow_after_arm_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_after_arm_closure() {
    let _a = p("fixture.rs:132:8 flow_after_arm_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:135:18 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:144:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:153:16 fl_get");
                let v = self.v.clone();
                if ok { Some(v) } else { None }
            }
        }
        let init: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(init);
        let b: i64 = 20;
        let a: i64 = ctx_src;
        let m: i64 = -5;
        let k = Gd { v: b, log: &log };
        match (Gd { v: a, log: &log }).fl_get(false) {
            Some(_v) => {}
            None => {
                let mut g = log.borrow_mut();
                g.push(m);
            }
        }
        let l = log.borrow();
        let r = l[1].clone();
        ctx_res = r;
        let _ = &k;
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
        let _a = p("fixture.rs:189:8 CtxImplI::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:198:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:207:16 fl_get");
                let v = self.v.clone();
                if ok { Some(v) } else { None }
            }
        }
        let init: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(init);
        let b: i64 = 20;
        let a: i64 = ctx_src;
        let m: i64 = -5;
        let k = Gd { v: b, log: &log };
        match (Gd { v: a, log: &log }).fl_get(false) {
            Some(_v) => {}
            None => {
                let mut g = log.borrow_mut();
                g.push(m);
            }
        }
        let l = log.borrow();
        let r = l[1].clone();
        ctx_res = r;
        let _ = &k;
        ctx_res
    }
}

pub fn flow_after_arm_iface() {
    let _a = p("fixture.rs:234:8 flow_after_arm_iface");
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
        let _a = p("fixture.rs:247:8 CtxBoxI::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:256:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:265:16 fl_get");
                let v = self.v.clone();
                if ok { Some(v) } else { None }
            }
        }
        let init: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(init);
        let b: i64 = 20;
        let a: i64 = ctx_src;
        let m: i64 = -5;
        let k = Gd { v: b, log: &log };
        match (Gd { v: a, log: &log }).fl_get(false) {
            Some(_v) => {}
            None => {
                let mut g = log.borrow_mut();
                g.push(m);
            }
        }
        let l = log.borrow();
        let r = l[1].clone();
        ctx_res = r;
        let _ = &k;
        self.f = ctx_res;
    }
}

pub fn flow_after_arm_field() {
    let _a = p("fixture.rs:292:8 flow_after_arm_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:301:8 ctx_elem_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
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
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    ctx_res = r;
    let _ = &k;
    [ctx_res]
}

pub fn flow_after_arm_elem() {
    let _a = p("fixture.rs:345:8 flow_after_arm_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:353:8 ctx_out_i");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:362:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:371:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = 20;
    let a: i64 = ctx_src;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    ctx_res = r;
    let _ = &k;
    *ctx_o = ctx_res;
}

pub fn flow_after_arm_ref() {
    let _a = p("fixture.rs:397:8 flow_after_arm_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:406:8 ctx_call_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:415:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:424:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    ctx_res = r;
    let _ = &k;
    ctx_res
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:450:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:457:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:464:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:474:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:483:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    ctx_res = r;
    let _ = &k;
    ctx_res
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:509:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:516:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:523:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:526:18 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:535:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:544:16 fl_get");
                let v = self.v.clone();
                if ok { Some(v) } else { None }
            }
        }
        let init: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(init);
        let b: i64 = ctx_src;
        let a: i64 = 10;
        let m: i64 = -5;
        let k = Gd { v: b, log: &log };
        match (Gd { v: a, log: &log }).fl_get(false) {
            Some(_v) => {}
            None => {
                let mut g = log.borrow_mut();
                g.push(m);
            }
        }
        let l = log.borrow();
        let r = l[1].clone();
        ctx_res = r;
        let _ = &k;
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
        let _a = p("fixture.rs:580:8 CtxImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:589:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:598:16 fl_get");
                let v = self.v.clone();
                if ok { Some(v) } else { None }
            }
        }
        let init: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(init);
        let b: i64 = ctx_src;
        let a: i64 = 10;
        let m: i64 = -5;
        let k = Gd { v: b, log: &log };
        match (Gd { v: a, log: &log }).fl_get(false) {
            Some(_v) => {}
            None => {
                let mut g = log.borrow_mut();
                g.push(m);
            }
        }
        let l = log.borrow();
        let r = l[1].clone();
        ctx_res = r;
        let _ = &k;
        ctx_res
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:625:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:638:8 CtxBoxC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        struct Gd<'a, T: Clone> {
            v: T,
            log: &'a std::cell::RefCell<Vec<T>>,
        }
        
        impl<T: Clone> Drop for Gd<'_, T> {
            fn drop(&mut self) {
                let _a = p("fixture.rs:647:16 drop");
                let v = self.v.clone();
                let mut g = self.log.borrow_mut();
                g.push(v);
            }
        }
        
        impl<T: Clone> Gd<'_, T> {
            fn fl_get(&self, ok: bool) -> Option<T> {
                let _a = p("fixture.rs:656:16 fl_get");
                let v = self.v.clone();
                if ok { Some(v) } else { None }
            }
        }
        let init: Vec<i64> = Vec::new();
        let log = std::cell::RefCell::new(init);
        let b: i64 = ctx_src;
        let a: i64 = 10;
        let m: i64 = -5;
        let k = Gd { v: b, log: &log };
        match (Gd { v: a, log: &log }).fl_get(false) {
            Some(_v) => {}
            None => {
                let mut g = log.borrow_mut();
                g.push(m);
            }
        }
        let l = log.borrow();
        let r = l[1].clone();
        ctx_res = r;
        let _ = &k;
        self.f = ctx_res;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:683:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:692:8 ctx_elem_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:701:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:710:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    ctx_res = r;
    let _ = &k;
    [ctx_res]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:736:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:744:8 ctx_out_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    struct Gd<'a, T: Clone> {
        v: T,
        log: &'a std::cell::RefCell<Vec<T>>,
    }
    
    impl<T: Clone> Drop for Gd<'_, T> {
        fn drop(&mut self) {
            let _a = p("fixture.rs:753:12 drop");
            let v = self.v.clone();
            let mut g = self.log.borrow_mut();
            g.push(v);
        }
    }
    
    impl<T: Clone> Gd<'_, T> {
        fn fl_get(&self, ok: bool) -> Option<T> {
            let _a = p("fixture.rs:762:12 fl_get");
            let v = self.v.clone();
            if ok { Some(v) } else { None }
        }
    }
    let init: Vec<i64> = Vec::new();
    let log = std::cell::RefCell::new(init);
    let b: i64 = ctx_src;
    let a: i64 = 10;
    let m: i64 = -5;
    let k = Gd { v: b, log: &log };
    match (Gd { v: a, log: &log }).fl_get(false) {
        Some(_v) => {}
        None => {
            let mut g = log.borrow_mut();
            g.push(m);
        }
    }
    let l = log.borrow();
    let r = l[1].clone();
    ctx_res = r;
    let _ = &k;
    *ctx_o = ctx_res;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:788:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
