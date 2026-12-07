use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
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
    sink(x);
}

pub fn flow_chain_first_call() {
    let _a = p("fixture.rs:38:8 flow_chain_first_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_chain_first_generic() {
    let _a = p("fixture.rs:44:8 flow_chain_first_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:50:8 ctx_gen_e");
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
    sink(x);
}

pub fn flow_chain_first_file() {
    let _a = p("fixture.rs:74:8 flow_chain_first_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_chain_first_pkg() {
    let _a = p("fixture.rs:80:8 flow_chain_first_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_chain_first_closure() {
    let _a = p("fixture.rs:86:8 flow_chain_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:89:18 closure");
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
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:121:8 CtxImplE::run");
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
        sink(x);
    }
}

pub fn flow_chain_first_iface() {
    let _a = p("fixture.rs:145:8 flow_chain_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_chain_first_field() {
    let _a = p("fixture.rs:156:8 flow_chain_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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
    sink(x);
}

pub fn flow_chain_first_elem() {
    let _a = p("fixture.rs:183:8 flow_chain_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:209:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_chain_first_ref() {
    let _a = p("fixture.rs:214:8 flow_chain_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:241:8 ctx_call_c");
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
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:264:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:270:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:276:8 ctx_gen_c");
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
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:300:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:306:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:312:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:315:18 closure");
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
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:347:8 CtxImplC::run");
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
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:371:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:382:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:409:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:435:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:440:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
    sink(x);
}
