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
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:20:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    m
}

pub fn flow_read_shared_call() {
    let _a = p("fixture.rs:36:8 flow_read_shared_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_shared_generic() {
    let _a = p("fixture.rs:43:8 flow_read_shared_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:50:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:56:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    m
}

pub fn flow_read_shared_file() {
    let _a = p("fixture.rs:72:8 flow_read_shared_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_shared_pkg() {
    let _a = p("fixture.rs:79:8 flow_read_shared_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_shared_closure() {
    let _a = p("fixture.rs:86:8 flow_read_shared_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:89:18 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:94:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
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
        let _a = p("fixture.rs:120:8 CtxImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:125:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
        m
    }
}

pub fn flow_read_shared_iface() {
    let _a = p("fixture.rs:142:8 flow_read_shared_iface");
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
        let _a = p("fixture.rs:155:8 CtxBoxE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:160:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
        self.f = m;
    }
}

pub fn flow_read_shared_field() {
    let _a = p("fixture.rs:177:8 flow_read_shared_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:186:8 ctx_elem_e");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:191:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    [m]
}

pub fn flow_read_shared_elem() {
    let _a = p("fixture.rs:207:8 flow_read_shared_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:215:8 ctx_out_e");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:220:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    *ctx_o = m;
}

pub fn flow_read_shared_ref() {
    let _a = p("fixture.rs:236:8 flow_read_shared_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:245:8 ctx_call_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:250:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    m
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:266:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:273:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:280:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:286:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    m
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:302:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:309:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:316:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:319:18 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:324:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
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
        let _a = p("fixture.rs:350:8 CtxImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:355:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
        m
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:372:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:385:8 CtxBoxC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:390:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
        self.f = m;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:407:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:416:8 ctx_elem_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:421:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    [m]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:437:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:445:8 ctx_out_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:450:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a as *const i64;
    let w = &mut m as *mut i64;
    unsafe {
        (*w).fl_acc(&*r);
    }
    *ctx_o = m;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:466:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_read_shared_bound() {
    let _a = p("fixture.rs:475:8 flow_read_shared_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:482:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:494:8 CtxBoundImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:499:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
        m
    }
}

pub fn flow_read_shared_impl_arg() {
    let _a = p("fixture.rs:516:8 flow_read_shared_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:523:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:535:8 CtxImplArgImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:540:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
        m
    }
}

pub fn flow_read_shared_impl_ret() {
    let _a = p("fixture.rs:557:8 flow_read_shared_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:565:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:577:8 CtxMakeImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:582:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
        m
    }
}

pub fn flow_read_shared_bound_dyn() {
    let _a = p("fixture.rs:599:8 flow_read_shared_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:606:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:618:8 CtxDynImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:623:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
        m
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:640:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:647:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:659:8 CtxBoundImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:664:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
        m
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:681:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:688:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:700:8 CtxImplArgImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:705:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
        m
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:722:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:730:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:742:8 CtxMakeImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:747:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
        m
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:764:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:771:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:783:8 CtxDynImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:788:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a as *const i64;
        let w = &mut m as *mut i64;
        unsafe {
            (*w).fl_acc(&*r);
        }
        m
    }
}
