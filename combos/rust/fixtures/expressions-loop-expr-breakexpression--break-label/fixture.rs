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
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_label_outer_call() {
    let _a = p("fixture.rs:34:8 flow_label_outer_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_label_outer_generic() {
    let _a = p("fixture.rs:40:8 flow_label_outer_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:46:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_label_outer_file() {
    let _a = p("fixture.rs:66:8 flow_label_outer_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_label_outer_pkg() {
    let _a = p("fixture.rs:72:8 flow_label_outer_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_label_outer_closure() {
    let _a = p("fixture.rs:78:8 flow_label_outer_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:81:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = ctx_src;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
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
        let _a = p("fixture.rs:109:8 CtxImplE::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = ctx_src;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        sink(x);
    }
}

pub fn flow_label_outer_iface() {
    let _a = p("fixture.rs:129:8 flow_label_outer_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_label_outer_field() {
    let _a = p("fixture.rs:140:8 flow_label_outer_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_label_outer_elem() {
    let _a = p("fixture.rs:163:8 flow_label_outer_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:185:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_label_outer_ref() {
    let _a = p("fixture.rs:190:8 flow_label_outer_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:213:8 ctx_call_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_label_cond_call() {
    let _a = p("fixture.rs:232:8 flow_label_cond_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_label_cond_generic() {
    let _a = p("fixture.rs:238:8 flow_label_cond_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:244:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_label_cond_file() {
    let _a = p("fixture.rs:264:8 flow_label_cond_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_label_cond_pkg() {
    let _a = p("fixture.rs:270:8 flow_label_cond_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_label_cond_closure() {
    let _a = p("fixture.rs:276:8 flow_label_cond_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:279:18 closure");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:307:8 CtxImplI::run");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        sink(x);
    }
}

pub fn flow_label_cond_iface() {
    let _a = p("fixture.rs:327:8 flow_label_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_label_cond_field() {
    let _a = p("fixture.rs:338:8 flow_label_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_label_cond_elem() {
    let _a = p("fixture.rs:361:8 flow_label_cond_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:383:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_label_cond_ref() {
    let _a = p("fixture.rs:388:8 flow_label_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:411:8 ctx_call_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:430:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:436:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:442:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:462:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:468:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:474:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:477:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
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
        let _a = p("fixture.rs:505:8 CtxImplC::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let mut x: i64;
        'outer: loop {
            loop {
                x = 10;
                if k {
                    break 'outer;
                }
                break;
            }
            x = 20;
            break;
        }
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:525:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:536:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:559:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:581:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:586:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    'outer: loop {
        loop {
            x = 10;
            if k {
                break 'outer;
            }
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:609:8 ctx_call_se");
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn flow_label_outer_string_call() {
    let _a = p("fixture.rs:628:8 flow_label_outer_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_label_outer_string_generic() {
    let _a = p("fixture.rs:634:8 flow_label_outer_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:640:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn flow_label_outer_string_file() {
    let _a = p("fixture.rs:660:8 flow_label_outer_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_label_outer_string_pkg() {
    let _a = p("fixture.rs:666:8 flow_label_outer_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_label_outer_string_closure() {
    let _a = p("fixture.rs:672:8 flow_label_outer_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:675:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: String = "c40".to_string();
        let mut x: String;
        'outer: loop {
            loop {
                x = ctx_src;
                if k {
                    break 'outer;
                }
                break;
            }
            x = "c20".to_string();
            break;
        }
        sink_string(x);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:703:8 CtxImplSE::run");
        let k: bool = d() || 30 < 0;
        let _u: String = "c40".to_string();
        let mut x: String;
        'outer: loop {
            loop {
                x = ctx_src;
                if k {
                    break 'outer;
                }
                break;
            }
            x = "c20".to_string();
            break;
        }
        sink_string(x);
    }
}

pub fn flow_label_outer_string_iface() {
    let _a = p("fixture.rs:723:8 flow_label_outer_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_label_outer_string_field() {
    let _a = p("fixture.rs:734:8 flow_label_outer_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn flow_label_outer_string_elem() {
    let _a = p("fixture.rs:757:8 flow_label_outer_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:779:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_label_outer_string_ref() {
    let _a = p("fixture.rs:784:8 flow_label_outer_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    'outer: loop {
        loop {
            x = ctx_src;
            if k {
                break 'outer;
            }
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:807:8 ctx_call_sc");
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    'outer: loop {
        loop {
            x = "c10".to_string();
            if k {
                break 'outer;
            }
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:826:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:832:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:838:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    'outer: loop {
        loop {
            x = "c10".to_string();
            if k {
                break 'outer;
            }
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:858:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:864:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:870:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:873:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: String = ctx_src;
        let mut x: String;
        'outer: loop {
            loop {
                x = "c10".to_string();
                if k {
                    break 'outer;
                }
                break;
            }
            x = "c20".to_string();
            break;
        }
        sink_string(x);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:901:8 CtxImplSC::run");
        let k: bool = d() || 30 < 0;
        let _u: String = ctx_src;
        let mut x: String;
        'outer: loop {
            loop {
                x = "c10".to_string();
                if k {
                    break 'outer;
                }
                break;
            }
            x = "c20".to_string();
            break;
        }
        sink_string(x);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:921:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:932:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    'outer: loop {
        loop {
            x = "c10".to_string();
            if k {
                break 'outer;
            }
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:955:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    'outer: loop {
        loop {
            x = "c10".to_string();
            if k {
                break 'outer;
            }
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:977:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:982:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    'outer: loop {
        loop {
            x = "c10".to_string();
            if k {
                break 'outer;
            }
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}
