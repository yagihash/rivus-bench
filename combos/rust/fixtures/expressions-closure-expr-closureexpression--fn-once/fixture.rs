use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let s = Box::new(a);
    let eat = || {
        let _a = p("fixture.rs:17:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}

pub fn flow_moved_capture_call() {
    let _a = p("fixture.rs:26:8 flow_moved_capture_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_moved_capture_generic() {
    let _a = p("fixture.rs:32:8 flow_moved_capture_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:38:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let s = Box::new(a);
    let eat = || {
        let _a = p("fixture.rs:44:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}

pub fn flow_moved_capture_closure() {
    let _a = p("fixture.rs:53:8 flow_moved_capture_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:56:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let s = Box::new(a);
        let eat = || {
            let _a = p("fixture.rs:61:19 closure");
            let owned = s;
            *owned
        };
        let r = eat();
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
        let _a = p("fixture.rs:79:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let s = Box::new(a);
        let eat = || {
            let _a = p("fixture.rs:84:19 closure");
            let owned = s;
            *owned
        };
        let r = eat();
        sink(r);
    }
}

pub fn flow_moved_capture_iface() {
    let _a = p("fixture.rs:94:8 flow_moved_capture_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_moved_capture_field() {
    let _a = p("fixture.rs:105:8 flow_moved_capture_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let s = Box::new(a);
    let eat = || {
        let _a = p("fixture.rs:114:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}

pub fn flow_moved_capture_elem() {
    let _a = p("fixture.rs:123:8 flow_moved_capture_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let s = Box::new(a);
    let eat = || {
        let _a = p("fixture.rs:131:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:140:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_moved_capture_ref() {
    let _a = p("fixture.rs:145:8 flow_moved_capture_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let s = Box::new(a);
    let eat = || {
        let _a = p("fixture.rs:154:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:163:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let s = Box::new(a);
    let eat = || {
        let _a = p("fixture.rs:168:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:177:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:183:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:189:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let s = Box::new(a);
    let eat = || {
        let _a = p("fixture.rs:195:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:204:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:207:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let s = Box::new(a);
        let eat = || {
            let _a = p("fixture.rs:212:19 closure");
            let owned = s;
            *owned
        };
        let r = eat();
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
        let _a = p("fixture.rs:230:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let s = Box::new(a);
        let eat = || {
            let _a = p("fixture.rs:235:19 closure");
            let owned = s;
            *owned
        };
        let r = eat();
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:245:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:256:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let s = Box::new(a);
    let eat = || {
        let _a = p("fixture.rs:265:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:274:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let s = Box::new(a);
    let eat = || {
        let _a = p("fixture.rs:282:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:291:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:296:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let s = Box::new(a);
    let eat = || {
        let _a = p("fixture.rs:305:15 closure");
        let owned = s;
        *owned
    };
    let r = eat();
    sink(r);
}
