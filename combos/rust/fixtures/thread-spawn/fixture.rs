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
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:19:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn flow_spawn_join_call() {
    let _a = p("fixture.rs:28:8 flow_spawn_join_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_spawn_join_generic() {
    let _a = p("fixture.rs:34:8 flow_spawn_join_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:40:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:45:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn flow_spawn_join_file() {
    let _a = p("fixture.rs:54:8 flow_spawn_join_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_spawn_join_pkg() {
    let _a = p("fixture.rs:60:8 flow_spawn_join_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_spawn_join_closure() {
    let _a = p("fixture.rs:66:8 flow_spawn_join_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:69:18 closure");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:73:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
        sink(v);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:91:8 CtxImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:95:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
        sink(v);
    }
}

pub fn flow_spawn_join_iface() {
    let _a = p("fixture.rs:105:8 flow_spawn_join_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_spawn_join_field() {
    let _a = p("fixture.rs:116:8 flow_spawn_join_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:124:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn flow_spawn_join_elem() {
    let _a = p("fixture.rs:133:8 flow_spawn_join_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:140:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:149:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_spawn_join_ref() {
    let _a = p("fixture.rs:154:8 flow_spawn_join_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:162:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:171:8 ctx_call_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:175:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:184:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:190:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:196:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:201:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:210:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:216:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:222:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:225:18 closure");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:229:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
        sink(v);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:247:8 CtxImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:251:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
        sink(v);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:261:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:272:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:280:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:289:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:296:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:305:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:310:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:318:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:327:8 ctx_call_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:331:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}

pub fn flow_spawn_join_string_call() {
    let _a = p("fixture.rs:340:8 flow_spawn_join_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_spawn_join_string_generic() {
    let _a = p("fixture.rs:346:8 flow_spawn_join_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:352:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:357:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}

pub fn flow_spawn_join_string_file() {
    let _a = p("fixture.rs:366:8 flow_spawn_join_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_spawn_join_string_pkg() {
    let _a = p("fixture.rs:372:8 flow_spawn_join_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_spawn_join_string_closure() {
    let _a = p("fixture.rs:378:8 flow_spawn_join_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:381:18 closure");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:385:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
        sink_string(v);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:403:8 CtxImplSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:407:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
        sink_string(v);
    }
}

pub fn flow_spawn_join_string_iface() {
    let _a = p("fixture.rs:417:8 flow_spawn_join_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_spawn_join_string_field() {
    let _a = p("fixture.rs:428:8 flow_spawn_join_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:436:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}

pub fn flow_spawn_join_string_elem() {
    let _a = p("fixture.rs:445:8 flow_spawn_join_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:452:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:461:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_spawn_join_string_ref() {
    let _a = p("fixture.rs:466:8 flow_spawn_join_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:474:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:483:8 ctx_call_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:487:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:496:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:502:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:508:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:513:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:522:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:528:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:534:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:537:18 closure");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:541:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
        sink_string(v);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:559:8 CtxImplSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:563:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
        sink_string(v);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:573:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:584:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:592:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:601:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:608:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:617:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:622:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:630:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}
