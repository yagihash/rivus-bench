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
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:16:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    v
}

pub fn flow_spawn_join_call() {
    let _a = p("fixture.rs:25:8 flow_spawn_join_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_spawn_join_generic() {
    let _a = p("fixture.rs:32:8 flow_spawn_join_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:39:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:44:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    v
}

pub fn flow_spawn_join_closure() {
    let _a = p("fixture.rs:53:8 flow_spawn_join_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:56:18 closure");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:60:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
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
        let _a = p("fixture.rs:79:8 CtxImplE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:83:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
        v
    }
}

pub fn flow_spawn_join_iface() {
    let _a = p("fixture.rs:93:8 flow_spawn_join_iface");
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
        let _a = p("fixture.rs:106:8 CtxBoxE::run");
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:110:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
        self.f = v;
    }
}

pub fn flow_spawn_join_field() {
    let _a = p("fixture.rs:120:8 flow_spawn_join_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:129:8 ctx_elem_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:133:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    [v]
}

pub fn flow_spawn_join_elem() {
    let _a = p("fixture.rs:142:8 flow_spawn_join_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:150:8 ctx_out_e");
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:154:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    *ctx_o = v;
}

pub fn flow_spawn_join_ref() {
    let _a = p("fixture.rs:163:8 flow_spawn_join_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:172:8 ctx_call_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:176:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    v
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:185:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:192:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:199:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:204:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    v
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:213:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:216:18 closure");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:220:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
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
        let _a = p("fixture.rs:239:8 CtxImplC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:243:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
        v
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:253:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:266:8 CtxBoxC::run");
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let h = std::thread::spawn(move || {
            let _a = p("fixture.rs:270:36 closure");
            x.clone()
        });
        let r = h.join();
        let v = r.unwrap();
        self.f = v;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:280:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:289:8 ctx_elem_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:293:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    [v]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:302:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:310:8 ctx_out_c");
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:314:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    *ctx_o = v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:323:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
