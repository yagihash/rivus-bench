use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let a1: i64 = ctx_src;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    x
}

pub fn flow_chain_first_call() {
    let _a = p("fixture.rs:35:8 flow_chain_first_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_chain_first_generic() {
    let _a = p("fixture.rs:42:8 flow_chain_first_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:49:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a1: i64 = ctx_src;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    x
}

pub fn flow_chain_first_closure() {
    let _a = p("fixture.rs:73:8 flow_chain_first_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:76:18 closure");
        let a1: i64 = ctx_src;
        let b1: i64 = 20;
        let mut o1: Option<i64> = if d() {
            Some(a1)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(b1)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = 40;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        x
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
        let _a = p("fixture.rs:109:8 CtxImplE::run");
        let a1: i64 = ctx_src;
        let b1: i64 = 20;
        let mut o1: Option<i64> = if d() {
            Some(a1)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(b1)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = 40;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        x
    }
}

pub fn flow_chain_first_iface() {
    let _a = p("fixture.rs:133:8 flow_chain_first_iface");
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
        let _a = p("fixture.rs:146:8 CtxBoxE::run");
        let a1: i64 = ctx_src;
        let b1: i64 = 20;
        let mut o1: Option<i64> = if d() {
            Some(a1)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(b1)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = 40;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        self.f = x;
    }
}

pub fn flow_chain_first_field() {
    let _a = p("fixture.rs:170:8 flow_chain_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:179:8 ctx_elem_e");
    let a1: i64 = ctx_src;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    [x]
}

pub fn flow_chain_first_elem() {
    let _a = p("fixture.rs:202:8 flow_chain_first_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:210:8 ctx_out_e");
    let a1: i64 = ctx_src;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = 40;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    *ctx_o = x;
}

pub fn flow_chain_first_ref() {
    let _a = p("fixture.rs:233:8 flow_chain_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:242:8 ctx_call_c");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    x
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:265:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:272:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:279:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a1: i64 = 10;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    x
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:303:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:306:18 closure");
        let a1: i64 = 10;
        let b1: i64 = 20;
        let mut o1: Option<i64> = if d() {
            Some(a1)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(b1)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = ctx_src;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        x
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
        let _a = p("fixture.rs:339:8 CtxImplC::run");
        let a1: i64 = 10;
        let b1: i64 = 20;
        let mut o1: Option<i64> = if d() {
            Some(a1)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(b1)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = ctx_src;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        x
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:363:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:376:8 CtxBoxC::run");
        let a1: i64 = 10;
        let b1: i64 = 20;
        let mut o1: Option<i64> = if d() {
            Some(a1)
        } else {
            None
        };
        let o2: Option<i64> = if d() {
            Some(b1)
        } else {
            None
        };
        let mut x: i64 = 30;
        let _u: i64 = ctx_src;
        while let Some(a) = o1 && let Some(b) = &o2 {
            x = a + b;
            o1 = None;
        }
        self.f = x;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:400:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:409:8 ctx_elem_c");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    [x]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:432:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:440:8 ctx_out_c");
    let a1: i64 = 10;
    let b1: i64 = 20;
    let mut o1: Option<i64> = if d() {
        Some(a1)
    } else {
        None
    };
    let o2: Option<i64> = if d() {
        Some(b1)
    } else {
        None
    };
    let mut x: i64 = 30;
    let _u: i64 = ctx_src;
    while let Some(a) = o1 && let Some(b) = &o2 {
        x = a + b;
        o1 = None;
    }
    *ctx_o = x;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:463:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
