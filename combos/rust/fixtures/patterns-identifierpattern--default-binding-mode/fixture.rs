use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let a: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = 30;
    let z: i64 = r + &x;
    sink(z);
}

pub fn flow_dbm_ref_call() {
    let _a = p("fixture.rs:41:8 flow_dbm_ref_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_dbm_ref_generic() {
    let _a = p("fixture.rs:47:8 flow_dbm_ref_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:53:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = 30;
    let z: i64 = r + &x;
    sink(z);
}

pub fn flow_dbm_ref_closure() {
    let _a = p("fixture.rs:83:8 flow_dbm_ref_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:86:18 closure");
        let a: i64 = ctx_src;
        let mut o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let r: i64 = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => 0,
        };
        match &mut o {
            Some(v) => {
                *v = 20;
            }
            None => {}
        }
        let x: i64 = match o {
            Some(w) => w,
            None => 0,
        };
        let _u: i64 = 30;
        let z: i64 = r + &x;
        sink(z);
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
        let a: i64 = ctx_src;
        let mut o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let r: i64 = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => 0,
        };
        match &mut o {
            Some(v) => {
                *v = 20;
            }
            None => {}
        }
        let x: i64 = match o {
            Some(w) => w,
            None => 0,
        };
        let _u: i64 = 30;
        let z: i64 = r + &x;
        sink(z);
    }
}

pub fn flow_dbm_ref_iface() {
    let _a = p("fixture.rs:154:8 flow_dbm_ref_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_dbm_ref_field() {
    let _a = p("fixture.rs:165:8 flow_dbm_ref_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = 30;
    let z: i64 = r + &x;
    sink(z);
}

pub fn flow_dbm_ref_elem() {
    let _a = p("fixture.rs:198:8 flow_dbm_ref_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = 30;
    let z: i64 = r + &x;
    sink(z);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:230:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_dbm_ref_ref() {
    let _a = p("fixture.rs:235:8 flow_dbm_ref_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = 30;
    let z: i64 = r + &x;
    sink(z);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:268:8 ctx_call_c");
    let a: i64 = 10;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = ctx_src;
    let z: i64 = r + &x;
    sink(z);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:297:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:303:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:309:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = ctx_src;
    let z: i64 = r + &x;
    sink(z);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:339:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:342:18 closure");
        let a: i64 = 10;
        let mut o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let r: i64 = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => 0,
        };
        match &mut o {
            Some(v) => {
                *v = 20;
            }
            None => {}
        }
        let x: i64 = match o {
            Some(w) => w,
            None => 0,
        };
        let _u: i64 = ctx_src;
        let z: i64 = r + &x;
        sink(z);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:380:8 CtxImplC::run");
        let a: i64 = 10;
        let mut o: Option<i64> = if d() {
            Some(a)
        } else {
            None
        };
        let r: i64 = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => 0,
        };
        match &mut o {
            Some(v) => {
                *v = 20;
            }
            None => {}
        }
        let x: i64 = match o {
            Some(w) => w,
            None => 0,
        };
        let _u: i64 = ctx_src;
        let z: i64 = r + &x;
        sink(z);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:410:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:421:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = ctx_src;
    let z: i64 = r + &x;
    sink(z);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:454:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = ctx_src;
    let z: i64 = r + &x;
    sink(z);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:486:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:491:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let mut o: Option<i64> = if d() {
        Some(a)
    } else {
        None
    };
    let r: i64 = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => 0,
    };
    match &mut o {
        Some(v) => {
            *v = 20;
        }
        None => {}
    }
    let x: i64 = match o {
        Some(w) => w,
        None => 0,
    };
    let _u: i64 = ctx_src;
    let z: i64 = r + &x;
    sink(z);
}
