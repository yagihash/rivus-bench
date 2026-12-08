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
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:20:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    r
}

pub fn flow_field_call() {
    let _a = p("fixture.rs:31:8 flow_field_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_field_generic() {
    let _a = p("fixture.rs:38:8 flow_field_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:45:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:51:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    r
}

pub fn flow_field_file() {
    let _a = p("fixture.rs:62:8 flow_field_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_field_pkg() {
    let _a = p("fixture.rs:69:8 flow_field_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_field_closure() {
    let _a = p("fixture.rs:76:8 flow_field_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:79:18 closure");
        struct FlCell<T> { v: T }
        
        impl<T: Clone> FlCell<T> {
            fn fl_get(self: &Self) -> T {
                let _a = p("fixture.rs:84:16 FlCell::fl_get");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_get();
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
        let _a = p("fixture.rs:105:8 CtxImplE::run");
        struct FlCell<T> { v: T }
        
        impl<T: Clone> FlCell<T> {
            fn fl_get(self: &Self) -> T {
                let _a = p("fixture.rs:110:16 FlCell::fl_get");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_get();
        r
    }
}

pub fn flow_field_iface() {
    let _a = p("fixture.rs:122:8 flow_field_iface");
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
        let _a = p("fixture.rs:135:8 CtxBoxE::run");
        struct FlCell<T> { v: T }
        
        impl<T: Clone> FlCell<T> {
            fn fl_get(self: &Self) -> T {
                let _a = p("fixture.rs:140:16 FlCell::fl_get");
                self.v.clone()
            }
        }
        let c = FlCell { v: ctx_src };
        let u: i64 = 20;
        let r = c.fl_get();
        self.f = r;
    }
}

pub fn flow_field_field() {
    let _a = p("fixture.rs:152:8 flow_field_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:161:8 ctx_elem_e");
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
    [r]
}

pub fn flow_field_elem() {
    let _a = p("fixture.rs:177:8 flow_field_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:185:8 ctx_out_e");
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:190:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: ctx_src };
    let u: i64 = 20;
    let r = c.fl_get();
    *ctx_o = r;
}

pub fn flow_field_ref() {
    let _a = p("fixture.rs:201:8 flow_field_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:210:8 ctx_call_c");
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:215:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:226:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:233:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:240:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:246:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:257:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:264:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:271:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:274:18 closure");
        struct FlCell<T> { v: T }
        
        impl<T: Clone> FlCell<T> {
            fn fl_get(self: &Self) -> T {
                let _a = p("fixture.rs:279:16 FlCell::fl_get");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_get();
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
        let _a = p("fixture.rs:300:8 CtxImplC::run");
        struct FlCell<T> { v: T }
        
        impl<T: Clone> FlCell<T> {
            fn fl_get(self: &Self) -> T {
                let _a = p("fixture.rs:305:16 FlCell::fl_get");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_get();
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:317:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:330:8 CtxBoxC::run");
        struct FlCell<T> { v: T }
        
        impl<T: Clone> FlCell<T> {
            fn fl_get(self: &Self) -> T {
                let _a = p("fixture.rs:335:16 FlCell::fl_get");
                self.v.clone()
            }
        }
        let c = FlCell { v: 10 };
        let u: i64 = ctx_src;
        let r = c.fl_get();
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:347:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:356:8 ctx_elem_c");
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:361:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:372:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:380:8 ctx_out_c");
    struct FlCell<T> { v: T }
    
    impl<T: Clone> FlCell<T> {
        fn fl_get(self: &Self) -> T {
            let _a = p("fixture.rs:385:12 FlCell::fl_get");
            self.v.clone()
        }
    }
    let c = FlCell { v: 10 };
    let u: i64 = ctx_src;
    let r = c.fl_get();
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:396:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
