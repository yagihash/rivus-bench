use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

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

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:551:8 ctx_call_se");
    let a: String = ctx_src;
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = "c30".to_string();
    let z: String = r + &x;
    sink_string(z);
}

pub fn flow_dbm_ref_string_call() {
    let _a = p("fixture.rs:580:8 flow_dbm_ref_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_dbm_ref_string_generic() {
    let _a = p("fixture.rs:586:8 flow_dbm_ref_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:592:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let a: String = ctx_src;
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = "c30".to_string();
    let z: String = r + &x;
    sink_string(z);
}

pub fn flow_dbm_ref_string_file() {
    let _a = p("fixture.rs:622:8 flow_dbm_ref_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_dbm_ref_string_pkg() {
    let _a = p("fixture.rs:628:8 flow_dbm_ref_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_dbm_ref_string_closure() {
    let _a = p("fixture.rs:634:8 flow_dbm_ref_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:637:18 closure");
        let a: String = ctx_src;
        let mut o: Option<String> = if d() {
            Some(a)
        } else {
            None
        };
        let r: String = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => String::new(),
        };
        match &mut o {
            Some(v) => {
                *v = "c20".to_string();
            }
            None => {}
        }
        let x: String = match o {
            Some(w) => w,
            None => String::new(),
        };
        let _u: String = "c30".to_string();
        let z: String = r + &x;
        sink_string(z);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:675:8 CtxImplSE::run");
        let a: String = ctx_src;
        let mut o: Option<String> = if d() {
            Some(a)
        } else {
            None
        };
        let r: String = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => String::new(),
        };
        match &mut o {
            Some(v) => {
                *v = "c20".to_string();
            }
            None => {}
        }
        let x: String = match o {
            Some(w) => w,
            None => String::new(),
        };
        let _u: String = "c30".to_string();
        let z: String = r + &x;
        sink_string(z);
    }
}

pub fn flow_dbm_ref_string_iface() {
    let _a = p("fixture.rs:705:8 flow_dbm_ref_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_dbm_ref_string_field() {
    let _a = p("fixture.rs:716:8 flow_dbm_ref_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = ctx_src;
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = "c30".to_string();
    let z: String = r + &x;
    sink_string(z);
}

pub fn flow_dbm_ref_string_elem() {
    let _a = p("fixture.rs:749:8 flow_dbm_ref_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = ctx_src;
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = "c30".to_string();
    let z: String = r + &x;
    sink_string(z);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:781:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_dbm_ref_string_ref() {
    let _a = p("fixture.rs:786:8 flow_dbm_ref_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = ctx_src;
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = "c30".to_string();
    let z: String = r + &x;
    sink_string(z);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:819:8 ctx_call_sc");
    let a: String = "c10".to_string();
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = ctx_src;
    let z: String = r + &x;
    sink_string(z);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:848:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:854:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:860:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let a: String = "c10".to_string();
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = ctx_src;
    let z: String = r + &x;
    sink_string(z);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:890:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:896:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:902:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:905:18 closure");
        let a: String = "c10".to_string();
        let mut o: Option<String> = if d() {
            Some(a)
        } else {
            None
        };
        let r: String = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => String::new(),
        };
        match &mut o {
            Some(v) => {
                *v = "c20".to_string();
            }
            None => {}
        }
        let x: String = match o {
            Some(w) => w,
            None => String::new(),
        };
        let _u: String = ctx_src;
        let z: String = r + &x;
        sink_string(z);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:943:8 CtxImplSC::run");
        let a: String = "c10".to_string();
        let mut o: Option<String> = if d() {
            Some(a)
        } else {
            None
        };
        let r: String = match &o {
            Some(v) => {
                (*v).clone()
            }
            None => String::new(),
        };
        match &mut o {
            Some(v) => {
                *v = "c20".to_string();
            }
            None => {}
        }
        let x: String = match o {
            Some(w) => w,
            None => String::new(),
        };
        let _u: String = ctx_src;
        let z: String = r + &x;
        sink_string(z);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:973:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:984:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = "c10".to_string();
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = ctx_src;
    let z: String = r + &x;
    sink_string(z);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1017:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = "c10".to_string();
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = ctx_src;
    let z: String = r + &x;
    sink_string(z);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1049:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1054:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = "c10".to_string();
    let mut o: Option<String> = if d() {
        Some(a)
    } else {
        None
    };
    let r: String = match &o {
        Some(v) => {
            (*v).clone()
        }
        None => String::new(),
    };
    match &mut o {
        Some(v) => {
            *v = "c20".to_string();
        }
        None => {}
    }
    let x: String = match o {
        Some(w) => w,
        None => String::new(),
    };
    let _u: String = ctx_src;
    let z: String = r + &x;
    sink_string(z);
}
