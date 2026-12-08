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
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    m
}

pub fn flow_read_shared_call() {
    let _a = p("fixture.rs:34:8 flow_read_shared_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_shared_generic() {
    let _a = p("fixture.rs:41:8 flow_read_shared_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:48:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:54:12 FlAcc::fl_acc");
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
    let _a = p("fixture.rs:68:8 flow_read_shared_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_shared_pkg() {
    let _a = p("fixture.rs:75:8 flow_read_shared_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_read_shared_closure() {
    let _a = p("fixture.rs:82:8 flow_read_shared_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:85:18 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:90:16 FlAcc::fl_acc");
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
        let _a = p("fixture.rs:114:8 CtxImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:119:16 FlAcc::fl_acc");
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
    let _a = p("fixture.rs:134:8 flow_read_shared_iface");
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
        let _a = p("fixture.rs:147:8 CtxBoxE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:152:16 FlAcc::fl_acc");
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
    let _a = p("fixture.rs:167:8 flow_read_shared_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:176:8 ctx_elem_e");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:181:12 FlAcc::fl_acc");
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
    let _a = p("fixture.rs:195:8 flow_read_shared_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:203:8 ctx_out_e");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:208:12 FlAcc::fl_acc");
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
    let _a = p("fixture.rs:222:8 flow_read_shared_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:231:8 ctx_call_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:236:12 FlAcc::fl_acc");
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
    let _a = p("fixture.rs:250:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:257:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:264:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:270:12 FlAcc::fl_acc");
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
    let _a = p("fixture.rs:284:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:291:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:298:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:301:18 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:306:16 FlAcc::fl_acc");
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
        let _a = p("fixture.rs:330:8 CtxImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:335:16 FlAcc::fl_acc");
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
    let _a = p("fixture.rs:350:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:363:8 CtxBoxC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:368:16 FlAcc::fl_acc");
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
    let _a = p("fixture.rs:383:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:392:8 ctx_elem_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:397:12 FlAcc::fl_acc");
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
    let _a = p("fixture.rs:411:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:419:8 ctx_out_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 { fn fl_acc(&mut self, o: &i64) { *self += *o; } }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:424:12 FlAcc::fl_acc");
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
    let _a = p("fixture.rs:438:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
