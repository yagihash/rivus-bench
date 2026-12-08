use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:20:12 rem_assign");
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
    x ^ w.0
}

pub fn flow_left_call() {
    let _a = p("fixture.rs:37:8 flow_left_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_generic() {
    let _a = p("fixture.rs:44:8 flow_left_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:51:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:57:12 rem_assign");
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
    x ^ w.0
}

pub fn flow_left_file() {
    let _a = p("fixture.rs:74:8 flow_left_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_pkg() {
    let _a = p("fixture.rs:81:8 flow_left_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_left_closure() {
    let _a = p("fixture.rs:88:8 flow_left_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:91:18 closure");
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:96:16 rem_assign");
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
        x ^ w.0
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
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:128:16 rem_assign");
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
        x ^ w.0
    }
}

pub fn flow_left_iface() {
    let _a = p("fixture.rs:146:8 flow_left_iface");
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
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:164:16 rem_assign");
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
        self.f = x ^ w.0;
    }
}

pub fn flow_left_field() {
    let _a = p("fixture.rs:182:8 flow_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:191:8 ctx_elem_e");
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:196:12 rem_assign");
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
    [x ^ w.0]
}

pub fn flow_left_elem() {
    let _a = p("fixture.rs:213:8 flow_left_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:221:8 ctx_out_e");
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:226:12 rem_assign");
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
    *ctx_o = x ^ w.0;
}

pub fn flow_left_ref() {
    let _a = p("fixture.rs:243:8 flow_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:252:8 ctx_call_c");
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:257:12 rem_assign");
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
    x ^ w.0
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
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:294:12 rem_assign");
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
    x ^ w.0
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
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:333:16 rem_assign");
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
        x ^ w.0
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
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:365:16 rem_assign");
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
        x ^ w.0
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
        struct OvA(i64);
        
        impl std::ops::RemAssign for OvA {
            fn rem_assign(&mut self, o: OvA) {
                let _a = p("fixture.rs:401:16 rem_assign");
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
        self.f = x ^ w.0;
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
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:433:12 rem_assign");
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
    [x ^ w.0]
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
    struct OvA(i64);
    
    impl std::ops::RemAssign for OvA {
        fn rem_assign(&mut self, o: OvA) {
            let _a = p("fixture.rs:463:12 rem_assign");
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
    *ctx_o = x ^ w.0;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:480:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
