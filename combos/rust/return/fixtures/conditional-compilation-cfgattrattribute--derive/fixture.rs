use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_i");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:21:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: ctx_src }, b: Part { v: 20 } };
    let c = w.clone();
    let r: i64 = c.a.v;
    r
}

pub fn flow_cfg_attr_derive_clone_call() {
    let _a = p("fixture.rs:37:8 flow_cfg_attr_derive_clone_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_cfg_attr_derive_clone_generic() {
    let _a = p("fixture.rs:44:8 flow_cfg_attr_derive_clone_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:51:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:58:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: ctx_src }, b: Part { v: 20 } };
    let c = w.clone();
    let r: i64 = c.a.v;
    r
}

pub fn flow_cfg_attr_derive_clone_file() {
    let _a = p("fixture.rs:74:8 flow_cfg_attr_derive_clone_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_cfg_attr_derive_clone_pkg() {
    let _a = p("fixture.rs:81:8 flow_cfg_attr_derive_clone_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_cfg_attr_derive_clone_closure() {
    let _a = p("fixture.rs:88:8 flow_cfg_attr_derive_clone_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:91:18 closure");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:97:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: ctx_src }, b: Part { v: 20 } };
        let c = w.clone();
        let r: i64 = c.a.v;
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
        let _a = p("fixture.rs:123:8 CtxImplI::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:129:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: ctx_src }, b: Part { v: 20 } };
        let c = w.clone();
        let r: i64 = c.a.v;
        r
    }
}

pub fn flow_cfg_attr_derive_clone_iface() {
    let _a = p("fixture.rs:146:8 flow_cfg_attr_derive_clone_iface");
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
        let _a = p("fixture.rs:159:8 CtxBoxI::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:165:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: ctx_src }, b: Part { v: 20 } };
        let c = w.clone();
        let r: i64 = c.a.v;
        self.f = r;
    }
}

pub fn flow_cfg_attr_derive_clone_field() {
    let _a = p("fixture.rs:182:8 flow_cfg_attr_derive_clone_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:191:8 ctx_elem_i");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:197:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: ctx_src }, b: Part { v: 20 } };
    let c = w.clone();
    let r: i64 = c.a.v;
    [r]
}

pub fn flow_cfg_attr_derive_clone_elem() {
    let _a = p("fixture.rs:213:8 flow_cfg_attr_derive_clone_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:221:8 ctx_out_i");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:227:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: ctx_src }, b: Part { v: 20 } };
    let c = w.clone();
    let r: i64 = c.a.v;
    *ctx_o = r;
}

pub fn flow_cfg_attr_derive_clone_ref() {
    let _a = p("fixture.rs:243:8 flow_cfg_attr_derive_clone_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:252:8 ctx_call_c");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:258:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: 10 }, b: Part { v: ctx_src } };
    let c = w.clone();
    let r: i64 = c.a.v;
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:274:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:281:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:288:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:295:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: 10 }, b: Part { v: ctx_src } };
    let c = w.clone();
    let r: i64 = c.a.v;
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:311:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:318:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:325:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:328:18 closure");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:334:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: 10 }, b: Part { v: ctx_src } };
        let c = w.clone();
        let r: i64 = c.a.v;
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
        let _a = p("fixture.rs:360:8 CtxImplC::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:366:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: 10 }, b: Part { v: ctx_src } };
        let c = w.clone();
        let r: i64 = c.a.v;
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:383:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:396:8 CtxBoxC::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:402:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: 10 }, b: Part { v: ctx_src } };
        let c = w.clone();
        let r: i64 = c.a.v;
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:419:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:428:8 ctx_elem_c");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:434:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: 10 }, b: Part { v: ctx_src } };
    let c = w.clone();
    let r: i64 = c.a.v;
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:450:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:458:8 ctx_out_c");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:464:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: 10 }, b: Part { v: ctx_src } };
    let c = w.clone();
    let r: i64 = c.a.v;
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:480:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_cfg_attr_derive_clone_bound() {
    let _a = p("fixture.rs:489:8 flow_cfg_attr_derive_clone_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_i(&CtxBoundImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:496:4 ctx_bound_i");
    ctx_r.run(ctx_p)
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:508:8 CtxBoundImplI::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:514:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: ctx_src }, b: Part { v: 20 } };
        let c = w.clone();
        let r: i64 = c.a.v;
        r
    }
}

pub fn flow_cfg_attr_derive_clone_impl_arg() {
    let _a = p("fixture.rs:531:8 flow_cfg_attr_derive_clone_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_i(&CtxImplArgImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:538:4 ctx_implarg_i");
    ctx_r.run(ctx_p)
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:550:8 CtxImplArgImplI::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:556:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: ctx_src }, b: Part { v: 20 } };
        let c = w.clone();
        let r: i64 = c.a.v;
        r
    }
}

pub fn flow_cfg_attr_derive_clone_impl_ret() {
    let _a = p("fixture.rs:573:8 flow_cfg_attr_derive_clone_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:581:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:593:8 CtxMakeImplI::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:599:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: ctx_src }, b: Part { v: 20 } };
        let c = w.clone();
        let r: i64 = c.a.v;
        r
    }
}

pub fn flow_cfg_attr_derive_clone_bound_dyn() {
    let _a = p("fixture.rs:616:8 flow_cfg_attr_derive_clone_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_i(&CtxDynImplI, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:623:4 ctx_dynarg_i");
    ctx_r.run(ctx_p)
}

trait CtxDynI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:635:8 CtxDynImplI::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:641:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: ctx_src }, b: Part { v: 20 } };
        let c = w.clone();
        let r: i64 = c.a.v;
        r
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:658:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:665:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:677:8 CtxBoundImplC::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:683:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: 10 }, b: Part { v: ctx_src } };
        let c = w.clone();
        let r: i64 = c.a.v;
        r
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:700:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:707:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:719:8 CtxImplArgImplC::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:725:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: 10 }, b: Part { v: ctx_src } };
        let c = w.clone();
        let r: i64 = c.a.v;
        r
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:742:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:750:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:762:8 CtxMakeImplC::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:768:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: 10 }, b: Part { v: ctx_src } };
        let c = w.clone();
        let r: i64 = c.a.v;
        r
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:785:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:792:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:804:8 CtxDynImplC::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:810:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: 10 }, b: Part { v: ctx_src } };
        let c = w.clone();
        let r: i64 = c.a.v;
        r
    }
}
