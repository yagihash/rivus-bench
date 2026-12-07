use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let mut x: i64 = ctx_src;
    let f = move || {
        let _a = p("fixture.rs:15:18 closure");
        x
    };
    x = 20;
    let w = x;
    let r = f();
    sink(r);
}

pub fn flow_copy_at_creation_call() {
    let _a = p("fixture.rs:25:8 flow_copy_at_creation_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_copy_at_creation_generic() {
    let _a = p("fixture.rs:31:8 flow_copy_at_creation_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:37:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = ctx_src;
    let f = move || {
        let _a = p("fixture.rs:41:18 closure");
        x
    };
    x = 20;
    let w = x;
    let r = f();
    sink(r);
}

pub fn flow_copy_at_creation_closure() {
    let _a = p("fixture.rs:51:8 flow_copy_at_creation_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:54:18 closure");
        let mut x: i64 = ctx_src;
        let f = move || {
            let _a = p("fixture.rs:57:22 closure");
            x
        };
        x = 20;
        let w = x;
        let r = f();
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
        let _a = p("fixture.rs:76:8 CtxImplE::run");
        let mut x: i64 = ctx_src;
        let f = move || {
            let _a = p("fixture.rs:79:22 closure");
            x
        };
        x = 20;
        let w = x;
        let r = f();
        sink(r);
    }
}

pub fn flow_copy_at_creation_iface() {
    let _a = p("fixture.rs:90:8 flow_copy_at_creation_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_copy_at_creation_field() {
    let _a = p("fixture.rs:101:8 flow_copy_at_creation_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut x: i64 = ctx_src;
    let f = move || {
        let _a = p("fixture.rs:108:18 closure");
        x
    };
    x = 20;
    let w = x;
    let r = f();
    sink(r);
}

pub fn flow_copy_at_creation_elem() {
    let _a = p("fixture.rs:118:8 flow_copy_at_creation_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut x: i64 = ctx_src;
    let f = move || {
        let _a = p("fixture.rs:124:18 closure");
        x
    };
    x = 20;
    let w = x;
    let r = f();
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:134:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_copy_at_creation_ref() {
    let _a = p("fixture.rs:139:8 flow_copy_at_creation_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut x: i64 = ctx_src;
    let f = move || {
        let _a = p("fixture.rs:146:18 closure");
        x
    };
    x = 20;
    let w = x;
    let r = f();
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:156:8 ctx_call_c");
    let mut x: i64 = 10;
    let f = move || {
        let _a = p("fixture.rs:159:18 closure");
        x
    };
    x = ctx_src;
    let w = x;
    let r = f();
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:169:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:175:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:181:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = 10;
    let f = move || {
        let _a = p("fixture.rs:185:18 closure");
        x
    };
    x = ctx_src;
    let w = x;
    let r = f();
    sink(r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:195:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:198:18 closure");
        let mut x: i64 = 10;
        let f = move || {
            let _a = p("fixture.rs:201:22 closure");
            x
        };
        x = ctx_src;
        let w = x;
        let r = f();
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
        let _a = p("fixture.rs:220:8 CtxImplC::run");
        let mut x: i64 = 10;
        let f = move || {
            let _a = p("fixture.rs:223:22 closure");
            x
        };
        x = ctx_src;
        let w = x;
        let r = f();
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:234:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:245:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut x: i64 = 10;
    let f = move || {
        let _a = p("fixture.rs:252:18 closure");
        x
    };
    x = ctx_src;
    let w = x;
    let r = f();
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:262:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut x: i64 = 10;
    let f = move || {
        let _a = p("fixture.rs:268:18 closure");
        x
    };
    x = ctx_src;
    let w = x;
    let r = f();
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:278:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:283:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut x: i64 = 10;
    let f = move || {
        let _a = p("fixture.rs:290:18 closure");
        x
    };
    x = ctx_src;
    let w = x;
    let r = f();
    sink(r);
}
