use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_i");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:18:12 clone");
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
    let _a = p("fixture.rs:34:8 flow_cfg_attr_derive_clone_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_cfg_attr_derive_clone_generic() {
    let _a = p("fixture.rs:40:8 flow_cfg_attr_derive_clone_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:46:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:53:12 clone");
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

pub fn flow_cfg_attr_derive_clone_closure() {
    let _a = p("fixture.rs:69:8 flow_cfg_attr_derive_clone_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:72:18 closure");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:78:16 clone");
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
        let _a = p("fixture.rs:103:8 CtxImplI::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:109:16 clone");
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
    let _a = p("fixture.rs:126:8 flow_cfg_attr_derive_clone_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_cfg_attr_derive_clone_field() {
    let _a = p("fixture.rs:137:8 flow_cfg_attr_derive_clone_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:147:12 clone");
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
    let _a = p("fixture.rs:163:8 flow_cfg_attr_derive_clone_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:172:12 clone");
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
    let _a = p("fixture.rs:188:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_cfg_attr_derive_clone_ref() {
    let _a = p("fixture.rs:193:8 flow_cfg_attr_derive_clone_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:203:12 clone");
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
    let _a = p("fixture.rs:219:8 ctx_call_c");
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:225:12 clone");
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
    let _a = p("fixture.rs:241:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:247:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:253:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:260:12 clone");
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:276:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:279:18 closure");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:285:16 clone");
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
        let _a = p("fixture.rs:310:8 CtxImplC::run");
        struct Part {
            v: i64,
        }
        impl Clone for Part {
            fn clone(&self) -> Part {
                let _a = p("fixture.rs:316:16 clone");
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
    let _a = p("fixture.rs:333:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:344:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:354:12 clone");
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
    let _a = p("fixture.rs:370:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:379:12 clone");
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
    let _a = p("fixture.rs:395:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:400:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    struct Part {
        v: i64,
    }
    impl Clone for Part {
        fn clone(&self) -> Part {
            let _a = p("fixture.rs:410:12 clone");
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
