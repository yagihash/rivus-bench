use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_i(ctx_src: i64) {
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
    sink(r);
}

pub fn flow_cfg_attr_derive_clone_call() {
    let _a = p("fixture.rs:37:8 flow_cfg_attr_derive_clone_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_cfg_attr_derive_clone_generic() {
    let _a = p("fixture.rs:43:8 flow_cfg_attr_derive_clone_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:49:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:56:12 clone");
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
    sink(r);
}

pub fn flow_cfg_attr_derive_clone_file() {
    let _a = p("fixture.rs:72:8 flow_cfg_attr_derive_clone_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_cfg_attr_derive_clone_pkg() {
    let _a = p("fixture.rs:78:8 flow_cfg_attr_derive_clone_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_cfg_attr_derive_clone_closure() {
    let _a = p("fixture.rs:84:8 flow_cfg_attr_derive_clone_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:87:18 closure");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:93:16 clone");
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
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:118:8 CtxImplI::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:124:16 clone");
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
        sink(r);
    }
}

pub fn flow_cfg_attr_derive_clone_iface() {
    let _a = p("fixture.rs:141:8 flow_cfg_attr_derive_clone_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_cfg_attr_derive_clone_field() {
    let _a = p("fixture.rs:152:8 flow_cfg_attr_derive_clone_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:162:12 clone");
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
    sink(r);
}

pub fn flow_cfg_attr_derive_clone_elem() {
    let _a = p("fixture.rs:178:8 flow_cfg_attr_derive_clone_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:187:12 clone");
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
    sink(r);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:203:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_cfg_attr_derive_clone_ref() {
    let _a = p("fixture.rs:208:8 flow_cfg_attr_derive_clone_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:218:12 clone");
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
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:234:8 ctx_call_c");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:240:12 clone");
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
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:256:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:262:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:268:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:275:12 clone");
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
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:291:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:297:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:303:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:306:18 closure");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:312:16 clone");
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
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:337:8 CtxImplC::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:343:16 clone");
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
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:360:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:371:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:381:12 clone");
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
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:397:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:406:12 clone");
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
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:422:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:427:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:437:12 clone");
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
    sink(r);
}

pub fn ctx_call_si(ctx_src: String) {
    let _a = p("fixture.rs:453:8 ctx_call_si");
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:459:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: ctx_src }, b: Part { v: "c20".to_string() } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

pub fn flow_cfg_attr_derive_clone_string_call() {
    let _a = p("fixture.rs:475:8 flow_cfg_attr_derive_clone_string_call");
    let ctx_s = source_string();
    ctx_call_si(ctx_s);
}

pub fn flow_cfg_attr_derive_clone_string_generic() {
    let _a = p("fixture.rs:481:8 flow_cfg_attr_derive_clone_string_generic");
    let ctx_s = source_string();
    ctx_gen_si(ctx_s);
}

pub fn ctx_gen_si<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:487:8 ctx_gen_si");
    let ctx_src: String = ctx_p.into();
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:494:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: ctx_src }, b: Part { v: "c20".to_string() } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

pub fn flow_cfg_attr_derive_clone_string_file() {
    let _a = p("fixture.rs:510:8 flow_cfg_attr_derive_clone_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_si(ctx_s);
}

pub fn flow_cfg_attr_derive_clone_string_pkg() {
    let _a = p("fixture.rs:516:8 flow_cfg_attr_derive_clone_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_si(ctx_s);
}

pub fn flow_cfg_attr_derive_clone_string_closure() {
    let _a = p("fixture.rs:522:8 flow_cfg_attr_derive_clone_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:525:18 closure");
        struct Part {
            v: String,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:531:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: ctx_src }, b: Part { v: "c20".to_string() } };
        let c = w.clone();
        let r: String = c.a.v;
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSI {
    fn run(&self, ctx_src: String);
}

struct CtxImplSI;

impl CtxRunnerSI for CtxImplSI {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:556:8 CtxImplSI::run");
        struct Part {
            v: String,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:562:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: ctx_src }, b: Part { v: "c20".to_string() } };
        let c = w.clone();
        let r: String = c.a.v;
        sink_string(r);
    }
}

pub fn flow_cfg_attr_derive_clone_string_iface() {
    let _a = p("fixture.rs:579:8 flow_cfg_attr_derive_clone_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSI = &CtxImplSI;
    ctx_r.run(ctx_s);
}

struct CtxBoxSI {
    f: String,
}

pub fn flow_cfg_attr_derive_clone_string_field() {
    let _a = p("fixture.rs:590:8 flow_cfg_attr_derive_clone_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSI { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:600:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: ctx_src }, b: Part { v: "c20".to_string() } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

pub fn flow_cfg_attr_derive_clone_string_elem() {
    let _a = p("fixture.rs:616:8 flow_cfg_attr_derive_clone_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:625:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: ctx_src }, b: Part { v: "c20".to_string() } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

pub fn ctx_store_si(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:641:8 ctx_store_si");
    *ctx_p = ctx_v;
}

pub fn flow_cfg_attr_derive_clone_string_ref() {
    let _a = p("fixture.rs:646:8 flow_cfg_attr_derive_clone_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_si(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:656:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: ctx_src }, b: Part { v: "c20".to_string() } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:672:8 ctx_call_sc");
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:678:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: "c10".to_string() }, b: Part { v: ctx_src } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:694:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:700:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:706:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:713:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: "c10".to_string() }, b: Part { v: ctx_src } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:729:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:735:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:741:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:744:18 closure");
        struct Part {
            v: String,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:750:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: "c10".to_string() }, b: Part { v: ctx_src } };
        let c = w.clone();
        let r: String = c.a.v;
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:775:8 CtxImplSC::run");
        struct Part {
            v: String,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:781:16 clone");
                Part { v: self.v.clone() }
            }
        }
        #[cfg_attr(debug_assertions, derive(Clone))]
        struct Whole {
            a: Part,
            b: Part,
        }
        let w = Whole { a: Part { v: "c10".to_string() }, b: Part { v: ctx_src } };
        let c = w.clone();
        let r: String = c.a.v;
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:798:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:809:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:819:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: "c10".to_string() }, b: Part { v: ctx_src } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:835:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:844:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: "c10".to_string() }, b: Part { v: ctx_src } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:860:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:865:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct Part {
        v: String,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:875:12 clone");
            Part { v: self.v.clone() }
        }
    }
    #[cfg_attr(debug_assertions, derive(Clone))]
    struct Whole {
        a: Part,
        b: Part,
    }
    let w = Whole { a: Part { v: "c10".to_string() }, b: Part { v: ctx_src } };
    let c = w.clone();
    let r: String = c.a.v;
    sink_string(r);
}
