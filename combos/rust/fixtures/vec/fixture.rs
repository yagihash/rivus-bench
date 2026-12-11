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
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:21:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn flow_vec_clone_call() {
    let _a = p("fixture.rs:33:8 flow_vec_clone_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_vec_clone_generic() {
    let _a = p("fixture.rs:39:8 flow_vec_clone_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:45:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:52:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn flow_vec_clone_file() {
    let _a = p("fixture.rs:64:8 flow_vec_clone_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_vec_clone_pkg() {
    let _a = p("fixture.rs:70:8 flow_vec_clone_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_vec_clone_closure() {
    let _a = p("fixture.rs:76:8 flow_vec_clone_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:79:18 closure");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:85:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: 20 };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:106:8 CtxImplE::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:112:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: 20 };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    }
}

pub fn flow_vec_clone_iface() {
    let _a = p("fixture.rs:125:8 flow_vec_clone_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_vec_clone_field() {
    let _a = p("fixture.rs:136:8 flow_vec_clone_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:146:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn flow_vec_clone_elem() {
    let _a = p("fixture.rs:158:8 flow_vec_clone_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:167:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:179:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_vec_clone_ref() {
    let _a = p("fixture.rs:184:8 flow_vec_clone_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:194:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: 20 };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:206:8 ctx_call_c");
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:212:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:224:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:230:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:236:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:243:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:255:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:261:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:267:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:270:18 closure");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:276:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: 10 };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:297:8 CtxImplC::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:303:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: 10 };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:316:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:327:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:337:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:349:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:358:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:370:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:375:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct P {
        v: i64,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:385:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: 10 };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink(c);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:397:8 ctx_call_se");
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:403:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: "c20".to_string() };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn flow_vec_clone_string_call() {
    let _a = p("fixture.rs:415:8 flow_vec_clone_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_vec_clone_string_generic() {
    let _a = p("fixture.rs:421:8 flow_vec_clone_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:427:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:434:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: "c20".to_string() };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn flow_vec_clone_string_file() {
    let _a = p("fixture.rs:446:8 flow_vec_clone_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_vec_clone_string_pkg() {
    let _a = p("fixture.rs:452:8 flow_vec_clone_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_vec_clone_string_closure() {
    let _a = p("fixture.rs:458:8 flow_vec_clone_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:461:18 closure");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:467:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: "c20".to_string() };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:488:8 CtxImplSE::run");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:494:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: "c20".to_string() };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    }
}

pub fn flow_vec_clone_string_iface() {
    let _a = p("fixture.rs:507:8 flow_vec_clone_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_vec_clone_string_field() {
    let _a = p("fixture.rs:518:8 flow_vec_clone_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:528:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: "c20".to_string() };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn flow_vec_clone_string_elem() {
    let _a = p("fixture.rs:540:8 flow_vec_clone_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:549:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: "c20".to_string() };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:561:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_vec_clone_string_ref() {
    let _a = p("fixture.rs:566:8 flow_vec_clone_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:576:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: ctx_src };
    let other = P { v: "c20".to_string() };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:588:8 ctx_call_sc");
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:594:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: "c10".to_string() };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:606:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:612:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:618:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:625:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: "c10".to_string() };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:637:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:643:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:649:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:652:18 closure");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:658:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: "c10".to_string() };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:679:8 CtxImplSC::run");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:685:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: "c10".to_string() };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:698:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:709:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:719:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: "c10".to_string() };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:731:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:740:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: "c10".to_string() };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:752:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:757:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct P {
        v: String,
    }
    impl Clone for P {
        fn clone(&self) -> P {
            let _a = p("fixture.rs:767:12 clone");
            P { v: self.v.clone() }
        }
    }
    let x = P { v: "c10".to_string() };
    let other = P { v: ctx_src };
    let v = vec![x; 3];
    let c = v[1].v.clone();
    sink_string(c);
}

pub fn flow_vec_clone_bound() {
    let _a = p("fixture.rs:779:8 flow_vec_clone_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:785:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:797:8 CtxBoundImplE::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:803:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: 20 };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    }
}

pub fn flow_vec_clone_impl_arg() {
    let _a = p("fixture.rs:816:8 flow_vec_clone_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:822:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:834:8 CtxImplArgImplE::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:840:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: 20 };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    }
}

pub fn flow_vec_clone_impl_ret() {
    let _a = p("fixture.rs:853:8 flow_vec_clone_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:860:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:872:8 CtxMakeImplE::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:878:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: 20 };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    }
}

pub fn flow_vec_clone_bound_dyn() {
    let _a = p("fixture.rs:891:8 flow_vec_clone_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:897:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:909:8 CtxDynImplE::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:915:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: 20 };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:928:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:934:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:946:8 CtxBoundImplC::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:952:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: 10 };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:965:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:971:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:983:8 CtxImplArgImplC::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:989:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: 10 };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1002:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1009:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1021:8 CtxMakeImplC::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:1027:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: 10 };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1040:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1046:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1058:8 CtxDynImplC::run");
        struct P {
            v: i64,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:1064:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: 10 };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink(c);
    }
}

pub fn flow_vec_clone_string_bound() {
    let _a = p("fixture.rs:1077:8 flow_vec_clone_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1083:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1095:8 CtxBoundImplSE::run");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:1101:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: "c20".to_string() };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    }
}

pub fn flow_vec_clone_string_impl_arg() {
    let _a = p("fixture.rs:1114:8 flow_vec_clone_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1120:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1132:8 CtxImplArgImplSE::run");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:1138:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: "c20".to_string() };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    }
}

pub fn flow_vec_clone_string_impl_ret() {
    let _a = p("fixture.rs:1151:8 flow_vec_clone_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1158:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1170:8 CtxMakeImplSE::run");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:1176:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: "c20".to_string() };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    }
}

pub fn flow_vec_clone_string_bound_dyn() {
    let _a = p("fixture.rs:1189:8 flow_vec_clone_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1195:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1207:8 CtxDynImplSE::run");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:1213:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: ctx_src };
        let other = P { v: "c20".to_string() };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1226:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1232:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1244:8 CtxBoundImplSC::run");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:1250:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: "c10".to_string() };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1263:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1269:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1281:8 CtxImplArgImplSC::run");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:1287:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: "c10".to_string() };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1300:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1307:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1319:8 CtxMakeImplSC::run");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:1325:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: "c10".to_string() };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1338:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1344:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1356:8 CtxDynImplSC::run");
        struct P {
            v: String,
        }
        impl Clone for P {
            fn clone(&self) -> P {
                let _a = p("fixture.rs:1362:16 clone");
                P { v: self.v.clone() }
            }
        }
        let x = P { v: "c10".to_string() };
        let other = P { v: ctx_src };
        let v = vec![x; 3];
        let c = v[1].v.clone();
        sink_string(c);
    }
}
