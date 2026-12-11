use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:21:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:28:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = ctx_src;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    r
}

pub fn flow_written_call() {
    let _a = p("fixture.rs:44:8 flow_written_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_written_generic() {
    let _a = p("fixture.rs:51:8 flow_written_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:58:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:65:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:72:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = ctx_src;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    r
}

pub fn flow_written_file() {
    let _a = p("fixture.rs:88:8 flow_written_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_written_pkg() {
    let _a = p("fixture.rs:95:8 flow_written_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_written_closure() {
    let _a = p("fixture.rs:102:8 flow_written_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:105:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:111:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:118:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = ctx_src;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:144:8 CtxImplE::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:150:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:157:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = ctx_src;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}

pub fn flow_written_iface() {
    let _a = p("fixture.rs:174:8 flow_written_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:187:8 CtxBoxE::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:193:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:200:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = ctx_src;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        self.f = r;
    }
}

pub fn flow_written_field() {
    let _a = p("fixture.rs:217:8 flow_written_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:226:8 ctx_elem_e");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:232:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:239:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = ctx_src;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    [r]
}

pub fn flow_written_elem() {
    let _a = p("fixture.rs:255:8 flow_written_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:263:8 ctx_out_e");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:269:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:276:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = ctx_src;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    *ctx_o = r;
}

pub fn flow_written_ref() {
    let _a = p("fixture.rs:292:8 flow_written_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:301:8 ctx_call_c");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:307:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:314:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = 30;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:330:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:337:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:344:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:351:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:358:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = 30;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:374:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:381:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:388:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:391:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:397:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:404:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = 30;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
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
        let _a = p("fixture.rs:430:8 CtxImplC::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:436:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:443:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = 30;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:460:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:473:8 CtxBoxC::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:479:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:486:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = 30;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:503:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:512:8 ctx_elem_c");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:518:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:525:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = 30;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:541:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:549:8 ctx_out_c");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:555:12 index");
            &self.0[i]
        }
    }
    
    impl<T> std::ops::IndexMut<usize> for OvX<T> {
        fn index_mut(&mut self, i: usize) -> &mut T {
            let _a = p("fixture.rs:562:12 index_mut");
            &mut self.0[i]
        }
    }
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let mut x = OvX(arr);
    x[0] = 30;
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:578:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_written_bound() {
    let _a = p("fixture.rs:587:8 flow_written_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:594:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:606:8 CtxBoundImplE::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:612:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:619:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = ctx_src;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}

pub fn flow_written_impl_arg() {
    let _a = p("fixture.rs:636:8 flow_written_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:643:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:655:8 CtxImplArgImplE::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:661:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:668:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = ctx_src;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}

pub fn flow_written_impl_ret() {
    let _a = p("fixture.rs:685:8 flow_written_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:693:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:705:8 CtxMakeImplE::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:711:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:718:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = ctx_src;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}

pub fn flow_written_bound_dyn() {
    let _a = p("fixture.rs:735:8 flow_written_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:742:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:754:8 CtxDynImplE::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:760:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:767:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = ctx_src;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:784:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:791:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:803:8 CtxBoundImplC::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:809:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:816:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = 30;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:833:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:840:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:852:8 CtxImplArgImplC::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:858:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:865:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = 30;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:882:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:890:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:902:8 CtxMakeImplC::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:908:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:915:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = 30;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:932:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:939:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:951:8 CtxDynImplC::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:957:16 index");
                &self.0[i]
            }
        }
        
        impl<T> std::ops::IndexMut<usize> for OvX<T> {
            fn index_mut(&mut self, i: usize) -> &mut T {
                let _a = p("fixture.rs:964:16 index_mut");
                &mut self.0[i]
            }
        }
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let mut x = OvX(arr);
        x[0] = 30;
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}
