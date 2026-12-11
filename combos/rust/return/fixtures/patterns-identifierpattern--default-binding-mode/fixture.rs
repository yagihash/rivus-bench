use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    z
}

pub fn flow_dbm_ref_call() {
    let _a = p("fixture.rs:44:8 flow_dbm_ref_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_dbm_ref_generic() {
    let _a = p("fixture.rs:51:8 flow_dbm_ref_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:58:8 ctx_gen_e");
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
    z
}

pub fn flow_dbm_ref_file() {
    let _a = p("fixture.rs:88:8 flow_dbm_ref_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_dbm_ref_pkg() {
    let _a = p("fixture.rs:95:8 flow_dbm_ref_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_dbm_ref_closure() {
    let _a = p("fixture.rs:102:8 flow_dbm_ref_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:105:18 closure");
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
        z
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
        let _a = p("fixture.rs:144:8 CtxImplE::run");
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
        z
    }
}

pub fn flow_dbm_ref_iface() {
    let _a = p("fixture.rs:174:8 flow_dbm_ref_iface");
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
        let _a = p("fixture.rs:187:8 CtxBoxE::run");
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
        self.f = z;
    }
}

pub fn flow_dbm_ref_field() {
    let _a = p("fixture.rs:217:8 flow_dbm_ref_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:226:8 ctx_elem_e");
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
    [z]
}

pub fn flow_dbm_ref_elem() {
    let _a = p("fixture.rs:255:8 flow_dbm_ref_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:263:8 ctx_out_e");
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
    *ctx_o = z;
}

pub fn flow_dbm_ref_ref() {
    let _a = p("fixture.rs:292:8 flow_dbm_ref_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:301:8 ctx_call_c");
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
    z
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:330:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:337:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:344:8 ctx_gen_c");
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
    z
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:374:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:381:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:388:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:391:18 closure");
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
        z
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
        let _a = p("fixture.rs:430:8 CtxImplC::run");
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
        z
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:460:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:473:8 CtxBoxC::run");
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
        self.f = z;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:503:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:512:8 ctx_elem_c");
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
    [z]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:541:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:549:8 ctx_out_c");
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
    *ctx_o = z;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:578:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_dbm_ref_bound() {
    let _a = p("fixture.rs:587:8 flow_dbm_ref_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:594:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:606:8 CtxBoundImplE::run");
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
        z
    }
}

pub fn flow_dbm_ref_impl_arg() {
    let _a = p("fixture.rs:636:8 flow_dbm_ref_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:643:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:655:8 CtxImplArgImplE::run");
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
        z
    }
}

pub fn flow_dbm_ref_impl_ret() {
    let _a = p("fixture.rs:685:8 flow_dbm_ref_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:693:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:705:8 CtxMakeImplE::run");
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
        z
    }
}

pub fn flow_dbm_ref_bound_dyn() {
    let _a = p("fixture.rs:735:8 flow_dbm_ref_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:742:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:754:8 CtxDynImplE::run");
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
        z
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:784:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:791:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:803:8 CtxBoundImplC::run");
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
        z
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:833:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:840:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:852:8 CtxImplArgImplC::run");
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
        z
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:882:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:890:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:902:8 CtxMakeImplC::run");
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
        z
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:932:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:939:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:951:8 CtxDynImplC::run");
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
        z
    }
}
