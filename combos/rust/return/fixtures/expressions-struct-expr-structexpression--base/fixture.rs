use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    if crate::rt::d() { s.f } else { s.g }
}

pub fn flow_written_call() {
    let _a = p("fixture.rs:29:8 flow_written_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_written_generic() {
    let _a = p("fixture.rs:36:8 flow_written_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:43:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    if crate::rt::d() { s.f } else { s.g }
}

pub fn flow_written_file() {
    let _a = p("fixture.rs:58:8 flow_written_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_written_pkg() {
    let _a = p("fixture.rs:65:8 flow_written_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_written_closure() {
    let _a = p("fixture.rs:72:8 flow_written_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:75:18 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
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
        let _a = p("fixture.rs:99:8 CtxImplE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
    }
}

pub fn flow_written_iface() {
    let _a = p("fixture.rs:114:8 flow_written_iface");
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
        let _a = p("fixture.rs:127:8 CtxBoxE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        self.f = if crate::rt::d() { s.f } else { s.g };
    }
}

pub fn flow_written_field() {
    let _a = p("fixture.rs:142:8 flow_written_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:151:8 ctx_elem_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    [if crate::rt::d() { s.f } else { s.g }]
}

pub fn flow_written_elem() {
    let _a = p("fixture.rs:165:8 flow_written_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:173:8 ctx_out_e");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let c: i64 = ctx_src;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    *ctx_o = if crate::rt::d() { s.f } else { s.g };
}

pub fn flow_written_ref() {
    let _a = p("fixture.rs:187:8 flow_written_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:196:8 ctx_call_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    if crate::rt::d() { s.f } else { s.g }
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:210:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:217:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:224:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    if crate::rt::d() { s.f } else { s.g }
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:239:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:246:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:253:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:256:18 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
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
        let _a = p("fixture.rs:280:8 CtxImplC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:295:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:308:8 CtxBoxC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        self.f = if crate::rt::d() { s.f } else { s.g };
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:323:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:332:8 ctx_elem_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    [if crate::rt::d() { s.f } else { s.g }]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:346:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:354:8 ctx_out_c");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let c: i64 = 30;
    let base = OvS { f: a, g: b };
    let s = OvS { f: c, ..base };
    *ctx_o = if crate::rt::d() { s.f } else { s.g };
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:368:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_written_bound() {
    let _a = p("fixture.rs:377:8 flow_written_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:384:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:396:8 CtxBoundImplE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
    }
}

pub fn flow_written_impl_arg() {
    let _a = p("fixture.rs:411:8 flow_written_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:418:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:430:8 CtxImplArgImplE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
    }
}

pub fn flow_written_impl_ret() {
    let _a = p("fixture.rs:445:8 flow_written_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:453:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:465:8 CtxMakeImplE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
    }
}

pub fn flow_written_bound_dyn() {
    let _a = p("fixture.rs:480:8 flow_written_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:487:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:499:8 CtxDynImplE::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let c: i64 = ctx_src;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:514:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:521:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:533:8 CtxBoundImplC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:548:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:555:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:567:8 CtxImplArgImplC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:582:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:590:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:602:8 CtxMakeImplC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:617:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:624:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:636:8 CtxDynImplC::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let c: i64 = 30;
        let base = OvS { f: a, g: b };
        let s = OvS { f: c, ..base };
        if crate::rt::d() { s.f } else { s.g }
    }
}
