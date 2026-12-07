use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:18:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:35:8 flow_left_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:41:8 flow_left_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:47:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:54:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:71:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:74:18 closure");
        struct OvW(i64);
        
        impl std::ops::Div for OvW {
            type Output = OvW;
            fn div(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:80:16 div");
                OvW(self.0 / o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a / b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x / y;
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
        let _a = p("fixture.rs:106:8 CtxImplE::run");
        struct OvW(i64);
        
        impl std::ops::Div for OvW {
            type Output = OvW;
            fn div(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:112:16 div");
                OvW(self.0 / o.0)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = (20 & 7) + 1;
        let _k = 30;
        let r = a / b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x / y;
        sink(r ^ q.0);
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:130:8 flow_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:141:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:151:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:168:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:177:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:194:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:199:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:209:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = (20 & 7) + 1;
    let _k = 30;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:226:8 ctx_call_c");
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:232:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:249:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:255:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:261:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:268:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:285:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:288:18 closure");
        struct OvW(i64);
        
        impl std::ops::Div for OvW {
            type Output = OvW;
            fn div(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:294:16 div");
                OvW(self.0 / o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a / b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x / y;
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
        let _a = p("fixture.rs:320:8 CtxImplC::run");
        struct OvW(i64);
        
        impl std::ops::Div for OvW {
            type Output = OvW;
            fn div(self, o: OvW) -> OvW {
                let _a = p("fixture.rs:326:16 div");
                OvW(self.0 / o.0)
            }
        }
        let a: i64 = 10;
        let b: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        let r = a / b;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let x = OvW(d);
        let y = OvW(e);
        let q = x / y;
        sink(r ^ q.0);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:344:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:355:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:365:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:382:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:391:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:408:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:413:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvW(i64);
    
    impl std::ops::Div for OvW {
        type Output = OvW;
        fn div(self, o: OvW) -> OvW {
            let _a = p("fixture.rs:423:12 div");
            OvW(self.0 / o.0)
        }
    }
    let a: i64 = 10;
    let b: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    let r = a / b;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let x = OvW(d);
    let y = OvW(e);
    let q = x / y;
    sink(r ^ q.0);
}
