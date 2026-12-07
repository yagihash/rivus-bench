use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:17:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn flow_field_call() {
    let _a = p("fixture.rs:28:8 flow_field_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_field_generic() {
    let _a = p("fixture.rs:34:8 flow_field_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:40:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:46:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn flow_field_closure() {
    let _a = p("fixture.rs:57:8 flow_field_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:60:18 closure");
        struct FlCell<T> { v: T }
        
        impl<T: Clone> FlCell<T> {
            fn fl_get(self: &Self) -> T {
                let _a = p("fixture.rs:65:16 FlCell::fl_get");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_get();
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:85:8 CtxImplE::run");
        struct FlCell<T> { v: T }
        
        impl<T: Clone> FlCell<T> {
            fn fl_get(self: &Self) -> T {
                let _a = p("fixture.rs:90:16 FlCell::fl_get");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_get();
        sink(r);
    }
}

pub fn flow_field_iface() {
    let _a = p("fixture.rs:102:8 flow_field_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_field_field() {
    let _a = p("fixture.rs:113:8 flow_field_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:122:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn flow_field_elem() {
    let _a = p("fixture.rs:133:8 flow_field_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:141:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:152:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_field_ref() {
    let _a = p("fixture.rs:157:8 flow_field_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:166:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:177:8 ctx_call_c");
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:182:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:193:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:199:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:205:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:211:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    sink(r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:222:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:225:18 closure");
        struct FlCell<T> { v: T }
        
        impl<T: Clone> FlCell<T> {
            fn fl_get(self: &Self) -> T {
                let _a = p("fixture.rs:230:16 FlCell::fl_get");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_get();
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:250:8 CtxImplC::run");
        struct FlCell<T> { v: T }
        
        impl<T: Clone> FlCell<T> {
            fn fl_get(self: &Self) -> T {
                let _a = p("fixture.rs:255:16 FlCell::fl_get");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_get();
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:267:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:278:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:287:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:298:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:306:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:317:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:322:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:331:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    sink(r);
}
