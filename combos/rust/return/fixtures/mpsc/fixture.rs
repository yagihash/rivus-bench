use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:19:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    v
}

pub fn flow_mpsc_send_call() {
    let _a = p("fixture.rs:29:8 flow_mpsc_send_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_mpsc_send_generic() {
    let _a = p("fixture.rs:36:8 flow_mpsc_send_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:43:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:51:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    v
}

pub fn flow_mpsc_send_closure() {
    let _a = p("fixture.rs:61:8 flow_mpsc_send_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:64:18 closure");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:71:36 closure");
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
        let _a = p("fixture.rs:91:8 CtxImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:98:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
        v
    }
}

pub fn flow_mpsc_send_iface() {
    let _a = p("fixture.rs:109:8 flow_mpsc_send_iface");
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
        let _a = p("fixture.rs:122:8 CtxBoxE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:129:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
        self.f = v;
    }
}

pub fn flow_mpsc_send_field() {
    let _a = p("fixture.rs:140:8 flow_mpsc_send_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:149:8 ctx_elem_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:156:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    [v]
}

pub fn flow_mpsc_send_elem() {
    let _a = p("fixture.rs:166:8 flow_mpsc_send_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:174:8 ctx_out_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:181:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    *ctx_o = v;
}

pub fn flow_mpsc_send_ref() {
    let _a = p("fixture.rs:191:8 flow_mpsc_send_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:200:8 ctx_call_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:207:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    v
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:217:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:224:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:231:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:239:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    v
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:249:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:252:18 closure");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:259:36 closure");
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
        let _a = p("fixture.rs:279:8 CtxImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let ch = std::sync::mpsc::channel::<i64>();
        let tx = ch.0;
        let rx = ch.1;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:286:36 closure");
            let _s = tx.send(x);
        });
        let _r = h.join();
        let got = rx.recv();
        let v = got.unwrap();
        v
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:297:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:310:8 CtxBoxC::run");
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
        self.f = v;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:328:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:337:8 ctx_elem_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:344:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    [v]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:354:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:362:8 ctx_out_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let ch = std::sync::mpsc::channel::<i64>();
    let tx = ch.0;
    let rx = ch.1;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:369:32 closure");
        let _s = tx.send(x);
    });
    let _r = h.join();
    let got = rx.recv();
    let v = got.unwrap();
    *ctx_o = v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:379:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
