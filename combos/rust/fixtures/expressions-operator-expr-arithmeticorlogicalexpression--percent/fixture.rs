use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:21:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:38:8 flow_left_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:44:8 flow_left_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:50:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:57:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn flow_left_file() {
    let _a = p("fixture.rs:74:8 flow_left_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_left_pkg() {
    let _a = p("fixture.rs:80:8 flow_left_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:86:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:89:18 closure");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:95:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        sink(r ^ q.0);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:121:8 CtxImplE::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:127:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        sink(r ^ q.0);
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:145:8 flow_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:156:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:166:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:183:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:192:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:209:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:214:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:224:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:241:8 ctx_call_c");
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:247:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:264:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:270:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:276:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:283:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:300:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:306:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:312:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:315:18 closure");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:321:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        sink(r ^ q.0);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:347:8 CtxImplC::run");
        struct OvW(i64);
        
        impl std::ops::Rem for OvW {
            type Output = OvW;
            fn rem(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:353:16 rem");
                OvW(self.0 % o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a % b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x % y;
        sink(r ^ q.0);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:371:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:382:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:392:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:409:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:418:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:435:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:440:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvW(i64);
    
    impl std::ops::Rem for OvW {
        type Output = OvW;
        fn rem(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:450:12 rem");
            OvW(self.0 % o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a % b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x % y;
    sink(r ^ q.0);
}
