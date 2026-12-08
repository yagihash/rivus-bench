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
    v
}

pub fn flow_mpsc_send_call() {
    let _a = p("fixture.rs:32:8 flow_mpsc_send_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_mpsc_send_generic() {
    let _a = p("fixture.rs:39:8 flow_mpsc_send_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:46:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:54:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    v
}

pub fn flow_mpsc_send_file() {
    let _a = p("fixture.rs:64:8 flow_mpsc_send_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_mpsc_send_pkg() {
    let _a = p("fixture.rs:71:8 flow_mpsc_send_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_mpsc_send_closure() {
    let _a = p("fixture.rs:78:8 flow_mpsc_send_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:81:18 closure");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:88:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
        v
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
        let _a = p("fixture.rs:108:8 CtxImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:115:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
        v
    }
}

pub fn flow_mpsc_send_iface() {
    let _a = p("fixture.rs:126:8 flow_mpsc_send_iface");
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
        let _a = p("fixture.rs:139:8 CtxBoxE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:146:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
        self.f = v;
    }
}

pub fn flow_mpsc_send_field() {
    let _a = p("fixture.rs:157:8 flow_mpsc_send_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:166:8 ctx_elem_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:173:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    [v]
}

pub fn flow_mpsc_send_elem() {
    let _a = p("fixture.rs:183:8 flow_mpsc_send_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:191:8 ctx_out_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:198:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    *ctx_o = v;
}

pub fn flow_mpsc_send_ref() {
    let _a = p("fixture.rs:208:8 flow_mpsc_send_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:217:8 ctx_call_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:224:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    v
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:234:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:241:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:248:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:256:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    v
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:266:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:273:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:280:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:283:18 closure");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:290:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
        v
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
        let _a = p("fixture.rs:310:8 CtxImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:317:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
        v
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:328:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:341:8 CtxBoxC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:348:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
        self.f = v;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:359:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:368:8 ctx_elem_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:375:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    [v]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:385:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:393:8 ctx_out_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:400:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    *ctx_o = v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:410:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
