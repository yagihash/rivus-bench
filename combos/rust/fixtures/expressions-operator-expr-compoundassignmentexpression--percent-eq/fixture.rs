use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:17:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:34:8 flow_left_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:40:8 flow_left_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:46:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:52:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:69:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:72:18 closure");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:77:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = ctx_src;
        let y: i64 = (20 & 7) + 1;
        let _k = 30;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:103:8 CtxImplE::run");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:108:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = ctx_src;
        let y: i64 = (20 & 7) + 1;
        let _k = 30;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:126:8 flow_left_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:137:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:146:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:163:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:171:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:188:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:193:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:202:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = ctx_src;
    let y: i64 = (20 & 7) + 1;
    let _k = 30;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:219:8 ctx_call_c");
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:224:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:241:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:247:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:253:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:259:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:276:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:279:18 closure");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:284:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = 10;
        let y: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:310:8 CtxImplC::run");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:315:16 rem_assign");
                self.0 %= o.0;
            }
        }
        let mut x: i64 = 10;
        let y: i64 = (20 & 7) + 1;
        let _k = ctx_src;
        x %= y;
        let d: i64 = 40;
        let e: i64 = (50 & 7) + 1;
        let mut w = OvA(d);
        let v = OvA(e);
        w %= v;
        sink(x ^ w.0);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:333:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:344:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:353:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:370:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:378:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:395:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:400:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:409:12 rem_assign");
            self.0 %= o.0;
        }
    }
    let mut x: i64 = 10;
    let y: i64 = (20 & 7) + 1;
    let _k = ctx_src;
    x %= y;
    let d: i64 = 40;
    let e: i64 = (50 & 7) + 1;
    let mut w = OvA(d);
    let v = OvA(e);
    w %= v;
    sink(x ^ w.0);
}
