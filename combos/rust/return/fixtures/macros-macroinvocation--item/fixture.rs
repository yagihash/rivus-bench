use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:16:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    declare!(y);
    let r = alpha(x);
    r
}

pub fn flow_item_call_call() {
    let _a = p("fixture.rs:29:8 flow_item_call_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_item_call_generic() {
    let _a = p("fixture.rs:36:8 flow_item_call_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:43:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:48:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    declare!(y);
    let r = alpha(x);
    r
}

pub fn flow_item_call_closure() {
    let _a = p("fixture.rs:61:8 flow_item_call_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:64:18 closure");
        macro_rules! declare {
            ($skip:expr) => {
                fn alpha(n: i64) -> i64 {
                    let _a = p("fixture.rs:68:20 alpha");
                    n + &-5
                }
            };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        declare!(y);
        let r = alpha(x);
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
        let _a = p("fixture.rs:91:8 CtxImplE::run");
        macro_rules! declare {
            ($skip:expr) => {
                fn alpha(n: i64) -> i64 {
                    let _a = p("fixture.rs:95:20 alpha");
                    n + &-5
                }
            };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        declare!(y);
        let r = alpha(x);
        r
    }
}

pub fn flow_item_call_iface() {
    let _a = p("fixture.rs:109:8 flow_item_call_iface");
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
        let _a = p("fixture.rs:122:8 CtxBoxE::run");
        macro_rules! declare {
            ($skip:expr) => {
                fn alpha(n: i64) -> i64 {
                    let _a = p("fixture.rs:126:20 alpha");
                    n + &-5
                }
            };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        declare!(y);
        let r = alpha(x);
        self.f = r;
    }
}

pub fn flow_item_call_field() {
    let _a = p("fixture.rs:140:8 flow_item_call_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:149:8 ctx_elem_e");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:153:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    declare!(y);
    let r = alpha(x);
    [r]
}

pub fn flow_item_call_elem() {
    let _a = p("fixture.rs:166:8 flow_item_call_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:174:8 ctx_out_e");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:178:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    declare!(y);
    let r = alpha(x);
    *ctx_o = r;
}

pub fn flow_item_call_ref() {
    let _a = p("fixture.rs:191:8 flow_item_call_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:200:8 ctx_call_c");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:204:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    declare!(y);
    let r = alpha(x);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:217:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:224:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:231:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:236:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    declare!(y);
    let r = alpha(x);
    r
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:249:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:252:18 closure");
        macro_rules! declare {
            ($skip:expr) => {
                fn alpha(n: i64) -> i64 {
                    let _a = p("fixture.rs:256:20 alpha");
                    n + &-5
                }
            };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        declare!(y);
        let r = alpha(x);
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
        let _a = p("fixture.rs:279:8 CtxImplC::run");
        macro_rules! declare {
            ($skip:expr) => {
                fn alpha(n: i64) -> i64 {
                    let _a = p("fixture.rs:283:20 alpha");
                    n + &-5
                }
            };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        declare!(y);
        let r = alpha(x);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:297:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:310:8 CtxBoxC::run");
        macro_rules! declare {
            ($skip:expr) => {
                fn alpha(n: i64) -> i64 {
                    let _a = p("fixture.rs:314:20 alpha");
                    n + &-5
                }
            };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        declare!(y);
        let r = alpha(x);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:328:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:337:8 ctx_elem_c");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:341:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    declare!(y);
    let r = alpha(x);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:354:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:362:8 ctx_out_c");
    macro_rules! declare {
        ($skip:expr) => {
            fn alpha(n: i64) -> i64 {
                let _a = p("fixture.rs:366:16 alpha");
                n + &-5
            }
        };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    declare!(y);
    let r = alpha(x);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:379:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
