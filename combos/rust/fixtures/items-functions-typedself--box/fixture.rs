use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: i64 = 20;
    let r = c.fl_open();
    sink(r);
}

pub fn flow_field_call() {
    let _a = p("fixture.rs:29:8 flow_field_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_field_generic() {
    let _a = p("fixture.rs:35:8 flow_field_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:41:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: i64 = 20;
    let r = c.fl_open();
    sink(r);
}

pub fn flow_field_file() {
    let _a = p("fixture.rs:56:8 flow_field_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_field_pkg() {
    let _a = p("fixture.rs:62:8 flow_field_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_field_closure() {
    let _a = p("fixture.rs:68:8 flow_field_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:71:18 closure");
        struct FlCell<T> { v: T }
        
        impl<T> FlCell<T> {
            fn fl_open(self: Box<Self>) -> T { self.v }
        }
        let a: i64 = ctx_src;
        let c = Box::new(FlCell { v: a });
        let u: i64 = 20;
        let r = c.fl_open();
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
        let _a = p("fixture.rs:94:8 CtxImplE::run");
        struct FlCell<T> { v: T }
        
        impl<T> FlCell<T> {
            fn fl_open(self: Box<Self>) -> T { self.v }
        }
        let a: i64 = ctx_src;
        let c = Box::new(FlCell { v: a });
        let u: i64 = 20;
        let r = c.fl_open();
        sink(r);
    }
}

pub fn flow_field_iface() {
    let _a = p("fixture.rs:109:8 flow_field_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_field_field() {
    let _a = p("fixture.rs:120:8 flow_field_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: i64 = 20;
    let r = c.fl_open();
    sink(r);
}

pub fn flow_field_elem() {
    let _a = p("fixture.rs:138:8 flow_field_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: i64 = 20;
    let r = c.fl_open();
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:155:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_field_ref() {
    let _a = p("fixture.rs:160:8 flow_field_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: i64 = 20;
    let r = c.fl_open();
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:178:8 ctx_call_c");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = 10;
    let c = Box::new(FlCell { v: a });
    let u: i64 = ctx_src;
    let r = c.fl_open();
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:192:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:198:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:204:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = 10;
    let c = Box::new(FlCell { v: a });
    let u: i64 = ctx_src;
    let r = c.fl_open();
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:219:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:225:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:231:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:234:18 closure");
        struct FlCell<T> { v: T }
        
        impl<T> FlCell<T> {
            fn fl_open(self: Box<Self>) -> T { self.v }
        }
        let a: i64 = 10;
        let c = Box::new(FlCell { v: a });
        let u: i64 = ctx_src;
        let r = c.fl_open();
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
        let _a = p("fixture.rs:257:8 CtxImplC::run");
        struct FlCell<T> { v: T }
        
        impl<T> FlCell<T> {
            fn fl_open(self: Box<Self>) -> T { self.v }
        }
        let a: i64 = 10;
        let c = Box::new(FlCell { v: a });
        let u: i64 = ctx_src;
        let r = c.fl_open();
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:272:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:283:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = 10;
    let c = Box::new(FlCell { v: a });
    let u: i64 = ctx_src;
    let r = c.fl_open();
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:301:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = 10;
    let c = Box::new(FlCell { v: a });
    let u: i64 = ctx_src;
    let r = c.fl_open();
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:318:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:323:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: i64 = 10;
    let c = Box::new(FlCell { v: a });
    let u: i64 = ctx_src;
    let r = c.fl_open();
    sink(r);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:341:8 ctx_call_se");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: String = "c20".to_string();
    let r = c.fl_open();
    sink_string(r);
}

pub fn flow_field_string_call() {
    let _a = p("fixture.rs:355:8 flow_field_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_field_string_generic() {
    let _a = p("fixture.rs:361:8 flow_field_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:367:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: String = "c20".to_string();
    let r = c.fl_open();
    sink_string(r);
}

pub fn flow_field_string_file() {
    let _a = p("fixture.rs:382:8 flow_field_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_field_string_pkg() {
    let _a = p("fixture.rs:388:8 flow_field_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_field_string_closure() {
    let _a = p("fixture.rs:394:8 flow_field_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:397:18 closure");
        struct FlCell<T> { v: T }
        
        impl<T> FlCell<T> {
            fn fl_open(self: Box<Self>) -> T { self.v }
        }
        let a: String = ctx_src;
        let c = Box::new(FlCell { v: a });
        let u: String = "c20".to_string();
        let r = c.fl_open();
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:420:8 CtxImplSE::run");
        struct FlCell<T> { v: T }
        
        impl<T> FlCell<T> {
            fn fl_open(self: Box<Self>) -> T { self.v }
        }
        let a: String = ctx_src;
        let c = Box::new(FlCell { v: a });
        let u: String = "c20".to_string();
        let r = c.fl_open();
        sink_string(r);
    }
}

pub fn flow_field_string_iface() {
    let _a = p("fixture.rs:435:8 flow_field_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_field_string_field() {
    let _a = p("fixture.rs:446:8 flow_field_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: String = "c20".to_string();
    let r = c.fl_open();
    sink_string(r);
}

pub fn flow_field_string_elem() {
    let _a = p("fixture.rs:464:8 flow_field_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: String = "c20".to_string();
    let r = c.fl_open();
    sink_string(r);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:481:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_field_string_ref() {
    let _a = p("fixture.rs:486:8 flow_field_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = ctx_src;
    let c = Box::new(FlCell { v: a });
    let u: String = "c20".to_string();
    let r = c.fl_open();
    sink_string(r);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:504:8 ctx_call_sc");
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = "c10".to_string();
    let c = Box::new(FlCell { v: a });
    let u: String = ctx_src;
    let r = c.fl_open();
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:518:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:524:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:530:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = "c10".to_string();
    let c = Box::new(FlCell { v: a });
    let u: String = ctx_src;
    let r = c.fl_open();
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:545:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:551:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:557:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:560:18 closure");
        struct FlCell<T> { v: T }
        
        impl<T> FlCell<T> {
            fn fl_open(self: Box<Self>) -> T { self.v }
        }
        let a: String = "c10".to_string();
        let c = Box::new(FlCell { v: a });
        let u: String = ctx_src;
        let r = c.fl_open();
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:583:8 CtxImplSC::run");
        struct FlCell<T> { v: T }
        
        impl<T> FlCell<T> {
            fn fl_open(self: Box<Self>) -> T { self.v }
        }
        let a: String = "c10".to_string();
        let c = Box::new(FlCell { v: a });
        let u: String = ctx_src;
        let r = c.fl_open();
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:598:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:609:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = "c10".to_string();
    let c = Box::new(FlCell { v: a });
    let u: String = ctx_src;
    let r = c.fl_open();
    sink_string(r);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:627:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = "c10".to_string();
    let c = Box::new(FlCell { v: a });
    let u: String = ctx_src;
    let r = c.fl_open();
    sink_string(r);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:644:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:649:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct FlCell<T> { v: T }
    
    impl<T> FlCell<T> {
        fn fl_open(self: Box<Self>) -> T { self.v }
    }
    let a: String = "c10".to_string();
    let c = Box::new(FlCell { v: a });
    let u: String = ctx_src;
    let r = c.fl_open();
    sink_string(r);
}
