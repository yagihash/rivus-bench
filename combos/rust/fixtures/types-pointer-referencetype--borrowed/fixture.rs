use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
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
    sink(m);
}

pub fn flow_read_shared_call() {
    let _a = p("fixture.rs:39:8 flow_read_shared_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_read_shared_generic() {
    let _a = p("fixture.rs:45:8 flow_read_shared_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:51:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:56:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:62:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink(m);
}

pub fn flow_read_shared_file() {
    let _a = p("fixture.rs:76:8 flow_read_shared_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_read_shared_pkg() {
    let _a = p("fixture.rs:82:8 flow_read_shared_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_read_shared_closure() {
    let _a = p("fixture.rs:88:8 flow_read_shared_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:91:18 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:95:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:101:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:124:8 CtxImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:128:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:134:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    }
}

pub fn flow_read_shared_iface() {
    let _a = p("fixture.rs:149:8 flow_read_shared_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_read_shared_field() {
    let _a = p("fixture.rs:160:8 flow_read_shared_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:168:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:174:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink(m);
}

pub fn flow_read_shared_elem() {
    let _a = p("fixture.rs:188:8 flow_read_shared_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:195:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:201:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink(m);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:215:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_read_shared_ref() {
    let _a = p("fixture.rs:220:8 flow_read_shared_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:228:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:234:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = ctx_src;
    let mut m: i64 = 20;
    let u: i64 = 30;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink(m);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:248:8 ctx_call_c");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:252:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:258:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink(m);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:272:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:278:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:284:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:289:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:295:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink(m);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:309:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:315:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:321:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:324:18 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:328:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:334:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:357:8 CtxImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:361:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:367:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:382:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:393:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:401:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:407:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink(m);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:421:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:428:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:434:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink(m);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:448:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:453:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:461:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:467:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: i64 = 10;
    let mut m: i64 = 20;
    let u: i64 = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink(m);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:481:8 ctx_call_se");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:485:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:491:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = ctx_src;
    let mut m: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink_string(m);
}

pub fn flow_read_shared_string_call() {
    let _a = p("fixture.rs:505:8 flow_read_shared_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_read_shared_string_generic() {
    let _a = p("fixture.rs:511:8 flow_read_shared_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:517:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:522:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:528:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = ctx_src;
    let mut m: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink_string(m);
}

pub fn flow_read_shared_string_file() {
    let _a = p("fixture.rs:542:8 flow_read_shared_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_read_shared_string_pkg() {
    let _a = p("fixture.rs:548:8 flow_read_shared_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_read_shared_string_closure() {
    let _a = p("fixture.rs:554:8 flow_read_shared_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:557:18 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:561:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:567:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = ctx_src;
        let mut m: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:590:8 CtxImplSE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:594:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:600:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = ctx_src;
        let mut m: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    }
}

pub fn flow_read_shared_string_iface() {
    let _a = p("fixture.rs:615:8 flow_read_shared_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_read_shared_string_field() {
    let _a = p("fixture.rs:626:8 flow_read_shared_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:634:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:640:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = ctx_src;
    let mut m: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink_string(m);
}

pub fn flow_read_shared_string_elem() {
    let _a = p("fixture.rs:654:8 flow_read_shared_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:661:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:667:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = ctx_src;
    let mut m: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink_string(m);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:681:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_read_shared_string_ref() {
    let _a = p("fixture.rs:686:8 flow_read_shared_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:694:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:700:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = ctx_src;
    let mut m: String = "c20".to_string();
    let u: String = "c30".to_string();
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink_string(m);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:714:8 ctx_call_sc");
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:718:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:724:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = "c10".to_string();
    let mut m: String = "c20".to_string();
    let u: String = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink_string(m);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:738:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:744:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:750:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:755:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:761:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = "c10".to_string();
    let mut m: String = "c20".to_string();
    let u: String = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink_string(m);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:775:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:781:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:787:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:790:18 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:794:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:800:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = "c10".to_string();
        let mut m: String = "c20".to_string();
        let u: String = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:823:8 CtxImplSC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:827:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:833:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = "c10".to_string();
        let mut m: String = "c20".to_string();
        let u: String = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:848:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:859:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:867:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:873:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = "c10".to_string();
    let mut m: String = "c20".to_string();
    let u: String = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink_string(m);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:887:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:894:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:900:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = "c10".to_string();
    let mut m: String = "c20".to_string();
    let u: String = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink_string(m);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:914:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:919:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlAcc { fn fl_acc(&mut self, o: &Self); }
    impl FlAcc for i64 {
        fn fl_acc(&mut self, o: &i64) {
            let _a = p("fixture.rs:927:12 FlAcc::fl_acc");
            *self += *o;
        }
    }
    impl FlAcc for String {
        fn fl_acc(&mut self, o: &String) {
            let _a = p("fixture.rs:933:12 FlAcc::fl_acc");
            self.push_str(o);
        }
    }
    let a: String = "c10".to_string();
    let mut m: String = "c20".to_string();
    let u: String = ctx_src;
    let r = &a;
    let w = &mut m;
    (*w).fl_acc(&*r);
    sink_string(m);
}

pub fn flow_read_shared_bound() {
    let _a = p("fixture.rs:947:8 flow_read_shared_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:953:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:965:8 CtxBoundImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:969:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:975:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    }
}

pub fn flow_read_shared_impl_arg() {
    let _a = p("fixture.rs:990:8 flow_read_shared_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:996:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1008:8 CtxImplArgImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1012:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1018:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    }
}

pub fn flow_read_shared_impl_ret() {
    let _a = p("fixture.rs:1033:8 flow_read_shared_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1040:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1052:8 CtxMakeImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1056:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1062:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    }
}

pub fn flow_read_shared_bound_dyn() {
    let _a = p("fixture.rs:1077:8 flow_read_shared_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1083:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1095:8 CtxDynImplE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1099:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1105:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1120:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1126:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1138:8 CtxBoundImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1142:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1148:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1163:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1169:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1181:8 CtxImplArgImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1185:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1191:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1206:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1213:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1225:8 CtxMakeImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1229:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1235:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1250:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1256:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1268:8 CtxDynImplC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1272:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1278:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    }
}

pub fn flow_read_shared_string_bound() {
    let _a = p("fixture.rs:1293:8 flow_read_shared_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1299:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1311:8 CtxBoundImplSE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1315:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1321:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = ctx_src;
        let mut m: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    }
}

pub fn flow_read_shared_string_impl_arg() {
    let _a = p("fixture.rs:1336:8 flow_read_shared_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1342:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1354:8 CtxImplArgImplSE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1358:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1364:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = ctx_src;
        let mut m: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    }
}

pub fn flow_read_shared_string_impl_ret() {
    let _a = p("fixture.rs:1379:8 flow_read_shared_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1386:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1398:8 CtxMakeImplSE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1402:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1408:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = ctx_src;
        let mut m: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    }
}

pub fn flow_read_shared_string_bound_dyn() {
    let _a = p("fixture.rs:1423:8 flow_read_shared_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1429:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1441:8 CtxDynImplSE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1445:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1451:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = ctx_src;
        let mut m: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1466:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1472:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1484:8 CtxBoundImplSC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1488:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1494:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = "c10".to_string();
        let mut m: String = "c20".to_string();
        let u: String = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1509:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1515:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1527:8 CtxImplArgImplSC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1531:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1537:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = "c10".to_string();
        let mut m: String = "c20".to_string();
        let u: String = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1552:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1559:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1571:8 CtxMakeImplSC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1575:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1581:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = "c10".to_string();
        let mut m: String = "c20".to_string();
        let u: String = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1596:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1602:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1614:8 CtxDynImplSC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:1618:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:1624:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = "c10".to_string();
        let mut m: String = "c20".to_string();
        let u: String = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    }
}
