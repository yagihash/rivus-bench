use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let _k = 40;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    r
}

pub fn flow_first_call() {
    let _a = p("fixture.rs:25:8 flow_first_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_first_generic() {
    let _a = p("fixture.rs:32:8 flow_first_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:39:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let _k = 40;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    r
}

pub fn flow_first_closure() {
    let _a = p("fixture.rs:53:8 flow_first_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:56:18 closure");
        let _k = 40;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let i = ((30 / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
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
        let _a = p("fixture.rs:79:8 CtxImplE::run");
        let _k = 40;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let i = ((30 / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
        r
    }
}

pub fn flow_first_iface() {
    let _a = p("fixture.rs:93:8 flow_first_iface");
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
        let _k = 40;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let i = ((30 / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
        self.f = r;
    }
}

pub fn flow_first_field() {
    let _a = p("fixture.rs:120:8 flow_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:129:8 ctx_elem_e");
    let _k = 40;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    [r]
}

pub fn flow_first_elem() {
    let _a = p("fixture.rs:142:8 flow_first_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:150:8 ctx_out_e");
    let _k = 40;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    *ctx_o = r;
}

pub fn flow_first_ref() {
    let _a = p("fixture.rs:163:8 flow_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:172:8 ctx_call_i");
    let _k = 40;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let i = ((ctx_src / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    r
}

pub fn flow_select_call() {
    let _a = p("fixture.rs:185:8 flow_select_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_select_generic() {
    let _a = p("fixture.rs:192:8 flow_select_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:199:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let _k = 40;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let i = ((ctx_src / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    r
}

pub fn flow_select_closure() {
    let _a = p("fixture.rs:213:8 flow_select_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:216:18 closure");
        let _k = 40;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let i = ((ctx_src / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:239:8 CtxImplI::run");
        let _k = 40;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let i = ((ctx_src / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
        r
    }
}

pub fn flow_select_iface() {
    let _a = p("fixture.rs:253:8 flow_select_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxI {
    f: i64,
}

impl CtxBoxI {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:266:8 CtxBoxI::run");
        let _k = 40;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let i = ((ctx_src / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
        self.f = r;
    }
}

pub fn flow_select_field() {
    let _a = p("fixture.rs:280:8 flow_select_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:289:8 ctx_elem_i");
    let _k = 40;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let i = ((ctx_src / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    [r]
}

pub fn flow_select_elem() {
    let _a = p("fixture.rs:302:8 flow_select_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:310:8 ctx_out_i");
    let _k = 40;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let i = ((ctx_src / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    *ctx_o = r;
}

pub fn flow_select_ref() {
    let _a = p("fixture.rs:323:8 flow_select_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:332:8 ctx_call_c");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:345:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:352:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:359:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    r
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:373:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:376:18 closure");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let i = ((30 / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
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
        let _a = p("fixture.rs:399:8 CtxImplC::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let i = ((30 / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:413:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:426:8 CtxBoxC::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let i = ((30 / 10) & 1) as usize;
        let f = a[0].clone();
        let t = a[i].clone();
        let r = if crate::rt::d() { f } else { t };
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:440:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:449:8 ctx_elem_c");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:462:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:470:8 ctx_out_c");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let i = ((30 / 10) & 1) as usize;
    let f = a[0].clone();
    let t = a[i].clone();
    let r = if crate::rt::d() { f } else { t };
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:483:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
