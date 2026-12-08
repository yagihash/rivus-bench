use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:18:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    r ^ q.0
}

pub fn flow_operand_call() {
    let _a = p("fixture.rs:32:8 flow_operand_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_operand_generic() {
    let _a = p("fixture.rs:39:8 flow_operand_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:46:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:53:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    r ^ q.0
}

pub fn flow_operand_closure() {
    let _a = p("fixture.rs:67:8 flow_operand_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:70:18 closure");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:76:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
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
        let _a = p("fixture.rs:100:8 CtxImplE::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:106:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
    }
}

pub fn flow_operand_iface() {
    let _a = p("fixture.rs:121:8 flow_operand_iface");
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
        let _a = p("fixture.rs:134:8 CtxBoxE::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:140:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        self.f = r ^ q.0;
    }
}

pub fn flow_operand_field() {
    let _a = p("fixture.rs:155:8 flow_operand_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:164:8 ctx_elem_e");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:170:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    [r ^ q.0]
}

pub fn flow_operand_elem() {
    let _a = p("fixture.rs:184:8 flow_operand_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:192:8 ctx_out_e");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:198:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = ctx_src;
    let _k = 20;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    *ctx_o = r ^ q.0;
}

pub fn flow_operand_ref() {
    let _a = p("fixture.rs:212:8 flow_operand_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:221:8 ctx_call_c");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:227:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    r ^ q.0
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:241:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:248:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:255:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:262:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    r ^ q.0
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:276:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:279:18 closure");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:285:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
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
        let _a = p("fixture.rs:309:8 CtxImplC::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:315:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        r ^ q.0
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:330:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:343:8 CtxBoxC::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:349:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        self.f = r ^ q.0;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:364:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:373:8 ctx_elem_c");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:379:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    [r ^ q.0]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:393:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:401:8 ctx_out_c");
    struct OvN(i64);
    
    impl std::ops::Not for OvN {
        type Output = OvN;
        fn not(self) -> OvN {
            let _a = p("fixture.rs:407:12 not");
            OvN(!self.0)
        }
    }
    let a: i64 = 10;
    let _k = ctx_src;
    let r = !a;
    let c: i64 = 30;
    let w = OvN(c);
    let q = !w;
    *ctx_o = r ^ q.0;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:421:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
