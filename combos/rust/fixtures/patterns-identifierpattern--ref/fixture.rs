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
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(ref v) => {
            (*v).clone()
        }
        None => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_ref_read_call() {
    let _a = p("fixture.rs:33:8 flow_ref_read_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_ref_read_generic() {
    let _a = p("fixture.rs:39:8 flow_ref_read_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:45:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(ref v) => {
            (*v).clone()
        }
        None => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_ref_read_file() {
    let _a = p("fixture.rs:64:8 flow_ref_read_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_ref_read_pkg() {
    let _a = p("fixture.rs:70:8 flow_ref_read_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_ref_read_closure() {
    let _a = p("fixture.rs:76:8 flow_ref_read_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:79:18 closure");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let x: i64 = match o {
            Some(ref v) => {
                (*v).clone()
            }
            None => 20,
        };
        let _u: i64 = 30;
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
        let _a = p("fixture.rs:106:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let x: i64 = match o {
            Some(ref v) => {
                (*v).clone()
            }
            None => 20,
        };
        let _u: i64 = 30;
        sink(x);
    }
}

pub fn flow_ref_read_iface() {
    let _a = p("fixture.rs:125:8 flow_ref_read_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_ref_read_field() {
    let _a = p("fixture.rs:136:8 flow_ref_read_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(ref v) => {
            (*v).clone()
        }
        None => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn flow_ref_read_elem() {
    let _a = p("fixture.rs:158:8 flow_ref_read_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(ref v) => {
            (*v).clone()
        }
        None => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:179:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_ref_read_ref() {
    let _a = p("fixture.rs:184:8 flow_ref_read_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(ref v) => {
            (*v).clone()
        }
        None => 20,
    };
    let _u: i64 = 30;
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:206:8 ctx_call_c");
    let a: i64 = 10;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(ref v) => {
            (*v).clone()
        }
        None => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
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
    let a: i64 = 10;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(ref v) => {
            (*v).clone()
        }
        None => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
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
        let a: i64 = 10;
        let o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let x: i64 = match o {
            Some(ref v) => {
                (*v).clone()
            }
            None => 20,
        };
        let _u: i64 = ctx_src;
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
        let _a = p("fixture.rs:297:8 CtxImplC::run");
        let a: i64 = 10;
        let o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let x: i64 = match o {
            Some(ref v) => {
                (*v).clone()
            }
            None => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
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
    let a: i64 = 10;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(ref v) => {
            (*v).clone()
        }
        None => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:349:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(ref v) => {
            (*v).clone()
        }
        None => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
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
    let a: i64 = 10;
    let o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let x: i64 = match o {
        Some(ref v) => {
            (*v).clone()
        }
        None => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}
