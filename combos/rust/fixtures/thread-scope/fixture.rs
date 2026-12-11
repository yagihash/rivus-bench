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

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:383:8 ctx_call_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:388:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:390:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn flow_scope_join_string_call() {
    let _a = p("fixture.rs:400:8 flow_scope_join_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_scope_join_string_generic() {
    let _a = p("fixture.rs:406:8 flow_scope_join_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:412:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:418:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:420:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn flow_scope_join_string_file() {
    let _a = p("fixture.rs:430:8 flow_scope_join_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_scope_join_string_pkg() {
    let _a = p("fixture.rs:436:8 flow_scope_join_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_scope_join_string_closure() {
    let _a = p("fixture.rs:442:8 flow_scope_join_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:445:18 closure");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:450:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:452:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:471:8 CtxImplSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:476:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:478:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    }
}

pub fn flow_scope_join_string_iface() {
    let _a = p("fixture.rs:489:8 flow_scope_join_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_scope_join_string_field() {
    let _a = p("fixture.rs:500:8 flow_scope_join_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:509:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:511:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn flow_scope_join_string_elem() {
    let _a = p("fixture.rs:521:8 flow_scope_join_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:529:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:531:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:541:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_scope_join_string_ref() {
    let _a = p("fixture.rs:546:8 flow_scope_join_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:555:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:557:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:567:8 ctx_call_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:572:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:574:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:584:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:590:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:596:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:602:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:604:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:614:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:620:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:626:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:629:18 closure");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:634:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:636:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:655:8 CtxImplSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:660:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:662:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:673:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:684:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:693:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:695:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:705:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:713:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:715:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:725:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:730:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let mut out: String = String::new();
    std::thread::scope(|s| {
        let _a = p("fixture.rs:739:25 closure");
        let h = s.spawn(move || {
            let _a = p("fixture.rs:741:25 inner");
            x.clone()
        });
        let r = h.join();
        out = r.unwrap();
    });
    sink_string(out);
}

pub fn flow_scope_join_bound() {
    let _a = p("fixture.rs:751:8 flow_scope_join_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:757:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:769:8 CtxBoundImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:774:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:776:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    }
}

pub fn flow_scope_join_impl_arg() {
    let _a = p("fixture.rs:787:8 flow_scope_join_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:793:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:805:8 CtxImplArgImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:810:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:812:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    }
}

pub fn flow_scope_join_impl_ret() {
    let _a = p("fixture.rs:823:8 flow_scope_join_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:830:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:842:8 CtxMakeImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:847:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:849:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    }
}

pub fn flow_scope_join_bound_dyn() {
    let _a = p("fixture.rs:860:8 flow_scope_join_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:866:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:878:8 CtxDynImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:883:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:885:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:896:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:902:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:914:8 CtxBoundImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:919:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:921:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:932:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:938:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:950:8 CtxImplArgImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:955:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:957:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:968:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:975:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:987:8 CtxMakeImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:992:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:994:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1005:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1011:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1023:8 CtxDynImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let mut out: i64 = 0;
        std::thread::scope(|s| {
            let _a = p("fixture.rs:1028:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:1030:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink(out);
    }
}

pub fn flow_scope_join_string_bound() {
    let _a = p("fixture.rs:1041:8 flow_scope_join_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1047:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1059:8 CtxBoundImplSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:1064:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:1066:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    }
}

pub fn flow_scope_join_string_impl_arg() {
    let _a = p("fixture.rs:1077:8 flow_scope_join_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1083:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1095:8 CtxImplArgImplSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:1100:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:1102:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    }
}

pub fn flow_scope_join_string_impl_ret() {
    let _a = p("fixture.rs:1113:8 flow_scope_join_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1120:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1132:8 CtxMakeImplSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:1137:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:1139:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    }
}

pub fn flow_scope_join_string_bound_dyn() {
    let _a = p("fixture.rs:1150:8 flow_scope_join_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1156:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1168:8 CtxDynImplSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:1173:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:1175:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1186:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1192:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1204:8 CtxBoundImplSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:1209:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:1211:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1222:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1228:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1240:8 CtxImplArgImplSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:1245:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:1247:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1258:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1265:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1277:8 CtxMakeImplSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:1282:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:1284:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1295:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1301:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1313:8 CtxDynImplSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let mut out: String = String::new();
        std::thread::scope(|s| {
            let _a = p("fixture.rs:1318:29 closure");
            let h = s.spawn(move || {
                let _a = p("fixture.rs:1320:29 inner");
                x.clone()
            });
            let r = h.join();
            out = r.unwrap();
        });
        sink_string(out);
    }
}
