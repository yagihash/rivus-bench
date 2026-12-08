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
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:22:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
}

pub fn flow_mpsc_send_call() {
    let _a = p("fixture.rs:32:8 flow_mpsc_send_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_mpsc_send_generic() {
    let _a = p("fixture.rs:38:8 flow_mpsc_send_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:44:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:52:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
}

pub fn flow_mpsc_send_file() {
    let _a = p("fixture.rs:62:8 flow_mpsc_send_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_mpsc_send_pkg() {
    let _a = p("fixture.rs:68:8 flow_mpsc_send_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_mpsc_send_closure() {
    let _a = p("fixture.rs:74:8 flow_mpsc_send_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:77:18 closure");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:84:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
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
        let _a = p("fixture.rs:103:8 CtxImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:110:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
        sink(v);
    }
}

pub fn flow_mpsc_send_iface() {
    let _a = p("fixture.rs:121:8 flow_mpsc_send_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_mpsc_send_field() {
    let _a = p("fixture.rs:132:8 flow_mpsc_send_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:143:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
}

pub fn flow_mpsc_send_elem() {
    let _a = p("fixture.rs:153:8 flow_mpsc_send_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:163:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:173:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_mpsc_send_ref() {
    let _a = p("fixture.rs:178:8 flow_mpsc_send_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:189:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:199:8 ctx_call_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:206:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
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
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:236:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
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
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:268:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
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
        let _a = p("fixture.rs:287:8 CtxImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:294:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
        sink(v);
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
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:327:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:337:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:347:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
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
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:373:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink(v);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:383:8 ctx_call_se");
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:390:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
}

pub fn flow_mpsc_send_string_call() {
    let _a = p("fixture.rs:400:8 flow_mpsc_send_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_mpsc_send_string_generic() {
    let _a = p("fixture.rs:406:8 flow_mpsc_send_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:412:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:420:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
}

pub fn flow_mpsc_send_string_file() {
    let _a = p("fixture.rs:430:8 flow_mpsc_send_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_mpsc_send_string_pkg() {
    let _a = p("fixture.rs:436:8 flow_mpsc_send_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_mpsc_send_string_closure() {
    let _a = p("fixture.rs:442:8 flow_mpsc_send_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:445:18 closure");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let ch = std::sync::mpsc::channel::<String>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:452:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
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
        let _a = p("fixture.rs:471:8 CtxImplSE::run");
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let ch = std::sync::mpsc::channel::<String>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:478:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
        sink_string(v);
    }
}

pub fn flow_mpsc_send_string_iface() {
    let _a = p("fixture.rs:489:8 flow_mpsc_send_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_mpsc_send_string_field() {
    let _a = p("fixture.rs:500:8 flow_mpsc_send_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:511:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
}

pub fn flow_mpsc_send_string_elem() {
    let _a = p("fixture.rs:521:8 flow_mpsc_send_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:531:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:541:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_mpsc_send_string_ref() {
    let _a = p("fixture.rs:546:8 flow_mpsc_send_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:557:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:567:8 ctx_call_sc");
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:574:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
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
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:604:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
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
        let ch = std::sync::mpsc::channel::<String>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:636:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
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
        let _a = p("fixture.rs:655:8 CtxImplSC::run");
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let ch = std::sync::mpsc::channel::<String>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:662:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
        sink_string(v);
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
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:695:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:705:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:715:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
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
    let ch = std::sync::mpsc::channel::<String>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:741:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    sink_string(v);
}
