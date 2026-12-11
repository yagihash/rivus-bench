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
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:17:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    v
}

pub fn flow_first_call() {
    let _a = p("fixture.rs:31:8 flow_first_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_first_generic() {
    let _a = p("fixture.rs:38:8 flow_first_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:45:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:48:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    v
}

pub fn flow_first_file() {
    let _a = p("fixture.rs:62:8 flow_first_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_first_pkg() {
    let _a = p("fixture.rs:69:8 flow_first_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_first_closure() {
    let _a = p("fixture.rs:76:8 flow_first_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:79:18 closure");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:81:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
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
        let _a = p("fixture.rs:105:8 CtxImplE::run");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:107:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
    }
}

pub fn flow_first_iface() {
    let _a = p("fixture.rs:122:8 flow_first_iface");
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
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:137:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        self.f = v;
    }
}

pub fn flow_first_field() {
    let _a = p("fixture.rs:152:8 flow_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:161:8 ctx_elem_e");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:163:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    [v]
}

pub fn flow_first_elem() {
    let _a = p("fixture.rs:177:8 flow_first_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:185:8 ctx_out_e");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:187:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    *ctx_o = v;
}

pub fn flow_first_ref() {
    let _a = p("fixture.rs:201:8 flow_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:210:8 ctx_call_c");
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:212:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    v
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
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:243:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    v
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
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:276:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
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
        let _a = p("fixture.rs:300:8 CtxImplC::run");
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:302:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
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
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:332:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        self.f = v;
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
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:358:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    [v]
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
    fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
    where 'b: 'a {
        let _a = p("fixture.rs:382:8 fl_pick");
        if c { x } else { y }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let c = crate::rt::d();
    let r = fl_pick(c, &a, &b);
    let v = (*r).clone();
    *ctx_o = v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:396:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_first_bound() {
    let _a = p("fixture.rs:405:8 flow_first_bound");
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
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:426:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
    }
}

pub fn flow_first_impl_arg() {
    let _a = p("fixture.rs:441:8 flow_first_impl_arg");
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
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:462:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
    }
}

pub fn flow_first_impl_ret() {
    let _a = p("fixture.rs:477:8 flow_first_impl_ret");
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
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:499:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
    }
}

pub fn flow_first_bound_dyn() {
    let _a = p("fixture.rs:514:8 flow_first_bound_dyn");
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
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:535:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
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
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:571:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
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
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:607:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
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
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:644:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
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
        fn fl_pick<'a, 'b, T>(c: bool, x: &'a T, y: &'b T) -> &'a T
        where 'b: 'a {
            let _a = p("fixture.rs:680:12 fl_pick");
            if c { x } else { y }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let c = crate::rt::d();
        let r = fl_pick(c, &a, &b);
        let v = (*r).clone();
        v
    }
}
