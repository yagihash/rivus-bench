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
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:19:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:25:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    m
}

pub fn flow_read_shared_call() {
    let _a = p("fixture.rs:39:8 flow_read_shared_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_shared_generic() {
    let _a = p("fixture.rs:46:8 flow_read_shared_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:53:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:58:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:64:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    m
}

pub fn flow_read_shared_file() {
    let _a = p("fixture.rs:78:8 flow_read_shared_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_shared_pkg() {
    let _a = p("fixture.rs:85:8 flow_read_shared_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_shared_closure() {
    let _a = p("fixture.rs:92:8 flow_read_shared_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:95:18 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:99:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:105:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        m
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
        let _a = p("fixture.rs:129:8 CtxImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:133:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:139:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        m
    }
}

pub fn flow_read_shared_iface() {
    let _a = p("fixture.rs:154:8 flow_read_shared_iface");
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
        let _a = p("fixture.rs:167:8 CtxBoxE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:171:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:177:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        self.f = m;
    }
}

pub fn flow_read_shared_field() {
    let _a = p("fixture.rs:192:8 flow_read_shared_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:201:8 ctx_elem_e");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:205:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:211:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    [m]
}

pub fn flow_read_shared_elem() {
    let _a = p("fixture.rs:225:8 flow_read_shared_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:233:8 ctx_out_e");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:237:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:243:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    *ctx_o = m;
}

pub fn flow_read_shared_ref() {
    let _a = p("fixture.rs:257:8 flow_read_shared_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:266:8 ctx_call_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:270:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:276:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    m
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:290:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:297:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:304:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:309:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:315:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    m
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:329:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:336:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:343:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:346:18 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:350:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:356:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        m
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
        let _a = p("fixture.rs:380:8 CtxImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:384:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:390:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        m
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:405:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:418:8 CtxBoxC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:422:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:428:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        self.f = m;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:443:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:452:8 ctx_elem_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:456:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:462:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    [m]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:476:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:484:8 ctx_out_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:488:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:494:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    *ctx_o = m;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:508:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_read_shared_bound() {
    let _a = p("fixture.rs:517:8 flow_read_shared_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:524:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:536:8 CtxBoundImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:540:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:546:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        m
    }
}

pub fn flow_read_shared_impl_arg() {
    let _a = p("fixture.rs:561:8 flow_read_shared_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:568:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:580:8 CtxImplArgImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:584:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:590:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        m
    }
}

pub fn flow_read_shared_impl_ret() {
    let _a = p("fixture.rs:605:8 flow_read_shared_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:613:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:625:8 CtxMakeImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:629:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:635:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        m
    }
}

pub fn flow_read_shared_bound_dyn() {
    let _a = p("fixture.rs:650:8 flow_read_shared_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:657:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:669:8 CtxDynImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:673:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:679:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        m
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:694:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:701:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:713:8 CtxBoundImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:717:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:723:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        m
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:738:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:745:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:757:8 CtxImplArgImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:761:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:767:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        m
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:782:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:790:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:802:8 CtxMakeImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:806:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:812:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        m
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:827:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:834:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:846:8 CtxDynImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:850:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:856:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        m
    }
}
