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
    let _k = 30;
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    r
}

pub fn flow_first_call() {
    let _a = p("fixture.rs:37:8 flow_first_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_first_generic() {
    let _a = p("fixture.rs:44:8 flow_first_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:51:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:58:12 index");
            &self.0[i]
        }
    }
    let _k = 30;
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    r
}

pub fn flow_first_file() {
    let _a = p("fixture.rs:74:8 flow_first_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_first_pkg() {
    let _a = p("fixture.rs:81:8 flow_first_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_first_closure() {
    let _a = p("fixture.rs:88:8 flow_first_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:91:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:97:16 index");
                &self.0[i]
            }
        }
        let _k = 30;
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let x = OvX(arr);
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
        let _a = p("fixture.rs:123:8 CtxImplE::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:129:16 index");
                &self.0[i]
            }
        }
        let _k = 30;
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}

pub fn flow_first_iface() {
    let _a = p("fixture.rs:146:8 flow_first_iface");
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
        let _a = p("fixture.rs:159:8 CtxBoxE::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:165:16 index");
                &self.0[i]
            }
        }
        let _k = 30;
        let p = ctx_src;
        let q = 20;
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        self.f = r;
    }
}

pub fn flow_first_field() {
    let _a = p("fixture.rs:182:8 flow_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:191:8 ctx_elem_e");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:197:12 index");
            &self.0[i]
        }
    }
    let _k = 30;
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    [r]
}

pub fn flow_first_elem() {
    let _a = p("fixture.rs:213:8 flow_first_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:221:8 ctx_out_e");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:227:12 index");
            &self.0[i]
        }
    }
    let _k = 30;
    let p = ctx_src;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    *ctx_o = r;
}

pub fn flow_first_ref() {
    let _a = p("fixture.rs:243:8 flow_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:252:8 ctx_call_c");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:258:12 index");
            &self.0[i]
        }
    }
    let _k = ctx_src;
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:274:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:281:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:288:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:295:12 index");
            &self.0[i]
        }
    }
    let _k = ctx_src;
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:311:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:318:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:325:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:328:18 closure");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:334:16 index");
                &self.0[i]
            }
        }
        let _k = ctx_src;
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let x = OvX(arr);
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
        let _a = p("fixture.rs:360:8 CtxImplC::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:366:16 index");
                &self.0[i]
            }
        }
        let _k = ctx_src;
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:383:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:396:8 CtxBoxC::run");
        struct OvX<T>([T; 2]);
        
        impl<T> std::ops::Index<usize> for OvX<T> {
            type Output = T;
            fn index(&self, i: usize) -> &T {
                let _a = p("fixture.rs:402:16 index");
                &self.0[i]
            }
        }
        let _k = ctx_src;
        let p = 10;
        let q = 20;
        let arr = [p, q];
        let x = OvX(arr);
        let f = x[0].clone();
        let s = x[1].clone();
        let r = if crate::rt::d() { f } else { s };
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:419:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:428:8 ctx_elem_c");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:434:12 index");
            &self.0[i]
        }
    }
    let _k = ctx_src;
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:450:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:458:8 ctx_out_c");
    struct OvX<T>([T; 2]);
    
    impl<T> std::ops::Index<usize> for OvX<T> {
        type Output = T;
        fn index(&self, i: usize) -> &T {
            let _a = p("fixture.rs:464:12 index");
            &self.0[i]
        }
    }
    let _k = ctx_src;
    let p = 10;
    let q = 20;
    let arr = [p, q];
    let x = OvX(arr);
    let f = x[0].clone();
    let s = x[1].clone();
    let r = if crate::rt::d() { f } else { s };
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:480:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
