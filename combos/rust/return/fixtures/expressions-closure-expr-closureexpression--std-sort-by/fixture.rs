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
    let i1: i64 = ctx_src;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:21:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn flow_element_first_call() {
    let _a = p("fixture.rs:31:8 flow_element_first_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_element_first_generic() {
    let _a = p("fixture.rs:38:8 flow_element_first_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:45:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = ctx_src;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:52:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn flow_element_first_file() {
    let _a = p("fixture.rs:62:8 flow_element_first_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_element_first_pkg() {
    let _a = p("fixture.rs:69:8 flow_element_first_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_element_first_closure() {
    let _a = p("fixture.rs:76:8 flow_element_first_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:79:18 closure");
        let i1: i64 = ctx_src;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = 30;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:85:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:105:8 CtxImplE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = 30;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:111:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn flow_element_first_iface() {
    let _a = p("fixture.rs:122:8 flow_element_first_iface");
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
        let _a = p("fixture.rs:135:8 CtxBoxE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = 30;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:141:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        self.f = r;
    }
}

pub fn flow_element_first_field() {
    let _a = p("fixture.rs:152:8 flow_element_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:161:8 ctx_elem_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:167:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    [r]
}

pub fn flow_element_first_elem() {
    let _a = p("fixture.rs:177:8 flow_element_first_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:185:8 ctx_out_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = 30;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:191:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    *ctx_o = r;
}

pub fn flow_element_first_ref() {
    let _a = p("fixture.rs:201:8 flow_element_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:210:8 ctx_call_c");
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:216:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:226:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:233:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:240:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:247:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:257:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:264:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:271:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:274:18 closure");
        let i1: i64 = 10;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:280:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:300:8 CtxImplC::run");
        let i1: i64 = 10;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:306:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:317:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:330:8 CtxBoxC::run");
        let i1: i64 = 10;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:336:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:347:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:356:8 ctx_elem_c");
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:362:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:372:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:380:8 ctx_out_c");
    let i1: i64 = 10;
    let i2: i64 = 20;
    let mut v: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    v.sort_by(|a, b| {
        let _a = p("fixture.rs:386:15 closure");
        a.cmp(b)
    });
    let first = v[0].clone();
    let second = v[1].clone();
    let r = if crate::rt::d() { first } else { second };
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:396:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_element_first_bound() {
    let _a = p("fixture.rs:405:8 flow_element_first_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:412:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:424:8 CtxBoundImplE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = 30;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:430:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn flow_element_first_impl_arg() {
    let _a = p("fixture.rs:441:8 flow_element_first_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:448:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:460:8 CtxImplArgImplE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = 30;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:466:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn flow_element_first_impl_ret() {
    let _a = p("fixture.rs:477:8 flow_element_first_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:485:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:497:8 CtxMakeImplE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = 30;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:503:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn flow_element_first_bound_dyn() {
    let _a = p("fixture.rs:514:8 flow_element_first_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:521:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:533:8 CtxDynImplE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = 30;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:539:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:550:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:557:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:569:8 CtxBoundImplC::run");
        let i1: i64 = 10;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:575:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:586:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:593:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:605:8 CtxImplArgImplC::run");
        let i1: i64 = 10;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:611:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:622:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:630:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:642:8 CtxMakeImplC::run");
        let i1: i64 = 10;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:648:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:659:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:666:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:678:8 CtxDynImplC::run");
        let i1: i64 = 10;
        let i2: i64 = 20;
        let mut v: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        v.sort_by(|a, b| {
            let _a = p("fixture.rs:684:19 closure");
            a.cmp(b)
        });
        let first = v[0].clone();
        let second = v[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}
