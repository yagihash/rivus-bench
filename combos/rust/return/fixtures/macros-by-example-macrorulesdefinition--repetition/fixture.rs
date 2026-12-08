use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    r
}

pub fn flow_repeat_first_call() {
    let _a = p("fixture.rs:24:8 flow_repeat_first_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_repeat_first_generic() {
    let _a = p("fixture.rs:31:8 flow_repeat_first_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:38:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    r
}

pub fn flow_repeat_first_closure() {
    let _a = p("fixture.rs:51:8 flow_repeat_first_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:54:18 closure");
        macro_rules! tail {
            ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let z: i64 = 30;
        let r = tail!(x, y, z);
        r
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
        let _a = p("fixture.rs:76:8 CtxImplE::run");
        macro_rules! tail {
            ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let z: i64 = 30;
        let r = tail!(x, y, z);
        r
    }
}

pub fn flow_repeat_first_iface() {
    let _a = p("fixture.rs:89:8 flow_repeat_first_iface");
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
        let _a = p("fixture.rs:102:8 CtxBoxE::run");
        macro_rules! tail {
            ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let z: i64 = 30;
        let r = tail!(x, y, z);
        self.f = r;
    }
}

pub fn flow_repeat_first_field() {
    let _a = p("fixture.rs:115:8 flow_repeat_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:124:8 ctx_elem_e");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    [r]
}

pub fn flow_repeat_first_elem() {
    let _a = p("fixture.rs:136:8 flow_repeat_first_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:144:8 ctx_out_e");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    *ctx_o = r;
}

pub fn flow_repeat_first_ref() {
    let _a = p("fixture.rs:156:8 flow_repeat_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:165:8 ctx_call_c");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:177:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:184:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:191:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    r
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:204:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:207:18 closure");
        macro_rules! tail {
            ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let z: i64 = 30;
        let r = tail!(x, y, z);
        r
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
        let _a = p("fixture.rs:229:8 CtxImplC::run");
        macro_rules! tail {
            ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let z: i64 = 30;
        let r = tail!(x, y, z);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:242:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:255:8 CtxBoxC::run");
        macro_rules! tail {
            ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let z: i64 = 30;
        let r = tail!(x, y, z);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:268:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:277:8 ctx_elem_c");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:289:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:297:8 ctx_out_c");
    macro_rules! tail {
        ($first:expr $(, $rest:expr)+) => { 0 $( + &$rest )+ };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let z: i64 = 30;
    let r = tail!(x, y, z);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:309:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
