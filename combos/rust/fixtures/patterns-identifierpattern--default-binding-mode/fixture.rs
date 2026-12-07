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
    let _a = p("fixture.rs:44:8 flow_dbm_ref_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_dbm_ref_generic() {
    let _a = p("fixture.rs:50:8 flow_dbm_ref_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:56:8 ctx_gen_e");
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

pub fn flow_dbm_ref_file() {
    let _a = p("fixture.rs:86:8 flow_dbm_ref_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_dbm_ref_pkg() {
    let _a = p("fixture.rs:92:8 flow_dbm_ref_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_dbm_ref_closure() {
    let _a = p("fixture.rs:98:8 flow_dbm_ref_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:101:18 closure");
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
        let _a = p("fixture.rs:139:8 CtxImplE::run");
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
    let _a = p("fixture.rs:169:8 flow_dbm_ref_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_dbm_ref_field() {
    let _a = p("fixture.rs:180:8 flow_dbm_ref_field");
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
    let _a = p("fixture.rs:213:8 flow_dbm_ref_elem");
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
    let _a = p("fixture.rs:245:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_dbm_ref_ref() {
    let _a = p("fixture.rs:250:8 flow_dbm_ref_ref");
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
    let _a = p("fixture.rs:283:8 ctx_call_c");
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
    let _a = p("fixture.rs:312:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:318:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:324:8 ctx_gen_c");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:354:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:360:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:366:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:369:18 closure");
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
        let _a = p("fixture.rs:407:8 CtxImplC::run");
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
    let _a = p("fixture.rs:437:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:448:8 ctrl_1_field");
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
    let _a = p("fixture.rs:481:8 ctrl_1_elem");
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
    let _a = p("fixture.rs:513:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:518:8 ctrl_1_ref");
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
