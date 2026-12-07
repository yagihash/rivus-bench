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
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:20:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:22:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn flow_scope_join_call() {
    let _a = p("fixture.rs:32:8 flow_scope_join_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_scope_join_generic() {
    let _a = p("fixture.rs:38:8 flow_scope_join_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:44:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:50:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:52:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn flow_scope_join_file() {
    let _a = p("fixture.rs:62:8 flow_scope_join_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_scope_join_pkg() {
    let _a = p("fixture.rs:68:8 flow_scope_join_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_scope_join_closure() {
    let _a = p("fixture.rs:74:8 flow_scope_join_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:77:18 closure");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:82:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:84:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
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
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:108:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:110:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    }
}

pub fn flow_scope_join_iface() {
    let _a = p("fixture.rs:121:8 flow_scope_join_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_scope_join_field() {
    let _a = p("fixture.rs:132:8 flow_scope_join_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:141:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:143:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn flow_scope_join_elem() {
    let _a = p("fixture.rs:153:8 flow_scope_join_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:161:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:163:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:173:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_scope_join_ref() {
    let _a = p("fixture.rs:178:8 flow_scope_join_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:187:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:189:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:199:8 ctx_call_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:204:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:206:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:216:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:222:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:228:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:234:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:236:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:246:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:252:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:258:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:261:18 closure");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:266:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:268:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:287:8 CtxImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:292:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:294:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:305:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:316:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:325:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:327:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:337:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:345:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:347:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:357:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:362:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let mut out: i64 = 0;
    std::thread::scope(|s| {
        let _a = p("fixture.rs:371:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:373:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink(out);
}
