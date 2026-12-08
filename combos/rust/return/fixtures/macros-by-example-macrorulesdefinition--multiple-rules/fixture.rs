use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    macro_rules! pick {
        () => { 0 };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let u: i64 = 30;
    let other = pick!(u);
    let r = pick!(x, y);
    r
}

pub fn flow_rule_left_call() {
    let _a = p("fixture.rs:27:8 flow_rule_left_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_rule_left_generic() {
    let _a = p("fixture.rs:34:8 flow_rule_left_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:41:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! pick {
        () => { 0 };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let u: i64 = 30;
    let other = pick!(u);
    let r = pick!(x, y);
    r
}

pub fn flow_rule_left_closure() {
    let _a = p("fixture.rs:57:8 flow_rule_left_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:60:18 closure");
        macro_rules! pick {
            () => { 0 };
            ($a:expr) => { $a };
            ($a:expr, $b:expr) => { $a + &$b };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let u: i64 = 30;
        let other = pick!(u);
        let r = pick!(x, y);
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
        let _a = p("fixture.rs:85:8 CtxImplE::run");
        macro_rules! pick {
            () => { 0 };
            ($a:expr) => { $a };
            ($a:expr, $b:expr) => { $a + &$b };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let u: i64 = 30;
        let other = pick!(u);
        let r = pick!(x, y);
        r
    }
}

pub fn flow_rule_left_iface() {
    let _a = p("fixture.rs:101:8 flow_rule_left_iface");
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
        let _a = p("fixture.rs:114:8 CtxBoxE::run");
        macro_rules! pick {
            () => { 0 };
            ($a:expr) => { $a };
            ($a:expr, $b:expr) => { $a + &$b };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let u: i64 = 30;
        let other = pick!(u);
        let r = pick!(x, y);
        self.f = r;
    }
}

pub fn flow_rule_left_field() {
    let _a = p("fixture.rs:130:8 flow_rule_left_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:139:8 ctx_elem_e");
    macro_rules! pick {
        () => { 0 };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let u: i64 = 30;
    let other = pick!(u);
    let r = pick!(x, y);
    [r]
}

pub fn flow_rule_left_elem() {
    let _a = p("fixture.rs:154:8 flow_rule_left_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:162:8 ctx_out_e");
    macro_rules! pick {
        () => { 0 };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let u: i64 = 30;
    let other = pick!(u);
    let r = pick!(x, y);
    *ctx_o = r;
}

pub fn flow_rule_left_ref() {
    let _a = p("fixture.rs:177:8 flow_rule_left_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:186:8 ctx_call_c");
    macro_rules! pick {
        () => { 0 };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = ctx_src;
    let other = pick!(u);
    let r = pick!(x, y);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:201:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:208:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:215:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! pick {
        () => { 0 };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = ctx_src;
    let other = pick!(u);
    let r = pick!(x, y);
    r
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:231:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:234:18 closure");
        macro_rules! pick {
            () => { 0 };
            ($a:expr) => { $a };
            ($a:expr, $b:expr) => { $a + &$b };
        }
        let x: i64 = 10;
        let y: i64 = 20;
        let u: i64 = ctx_src;
        let other = pick!(u);
        let r = pick!(x, y);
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
        let _a = p("fixture.rs:259:8 CtxImplC::run");
        macro_rules! pick {
            () => { 0 };
            ($a:expr) => { $a };
            ($a:expr, $b:expr) => { $a + &$b };
        }
        let x: i64 = 10;
        let y: i64 = 20;
        let u: i64 = ctx_src;
        let other = pick!(u);
        let r = pick!(x, y);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:275:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:288:8 CtxBoxC::run");
        macro_rules! pick {
            () => { 0 };
            ($a:expr) => { $a };
            ($a:expr, $b:expr) => { $a + &$b };
        }
        let x: i64 = 10;
        let y: i64 = 20;
        let u: i64 = ctx_src;
        let other = pick!(u);
        let r = pick!(x, y);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:304:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:313:8 ctx_elem_c");
    macro_rules! pick {
        () => { 0 };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = ctx_src;
    let other = pick!(u);
    let r = pick!(x, y);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:328:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:336:8 ctx_out_c");
    macro_rules! pick {
        () => { 0 };
        ($a:expr) => { $a };
        ($a:expr, $b:expr) => { $a + &$b };
    }
    let x: i64 = 10;
    let y: i64 = 20;
    let u: i64 = ctx_src;
    let other = pick!(u);
    let r = pick!(x, y);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:351:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
