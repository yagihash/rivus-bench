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
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn flow_value_first_call() {
    let _a = p("fixture.rs:36:8 flow_value_first_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_value_first_generic() {
    let _a = p("fixture.rs:42:8 flow_value_first_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:48:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn flow_value_first_file() {
    let _a = p("fixture.rs:70:8 flow_value_first_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_value_first_pkg() {
    let _a = p("fixture.rs:76:8 flow_value_first_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_value_first_closure() {
    let _a = p("fixture.rs:82:8 flow_value_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:85:18 closure");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break 20;
            }
        };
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
        let _a = p("fixture.rs:115:8 CtxImplE::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break 20;
            }
        };
        sink(x);
    }
}

pub fn flow_value_first_iface() {
    let _a = p("fixture.rs:137:8 flow_value_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_value_first_field() {
    let _a = p("fixture.rs:148:8 flow_value_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn flow_value_first_elem() {
    let _a = p("fixture.rs:173:8 flow_value_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:197:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_value_first_ref() {
    let _a = p("fixture.rs:202:8 flow_value_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:227:8 ctx_call_i");
    let k: i64 = if d() || ctx_src < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn flow_value_exit_call() {
    let _a = p("fixture.rs:248:8 flow_value_exit_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_value_exit_generic() {
    let _a = p("fixture.rs:254:8 flow_value_exit_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:260:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let k: i64 = if d() || ctx_src < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn flow_value_exit_file() {
    let _a = p("fixture.rs:282:8 flow_value_exit_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_value_exit_pkg() {
    let _a = p("fixture.rs:288:8 flow_value_exit_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_value_exit_closure() {
    let _a = p("fixture.rs:294:8 flow_value_exit_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:297:18 closure");
        let k: i64 = if d() || ctx_src < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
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
        let _a = p("fixture.rs:327:8 CtxImplI::run");
        let k: i64 = if d() || ctx_src < 0 {
            1
        } else {
            2
        };
        let _u: i64 = 40;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        sink(x);
    }
}

pub fn flow_value_exit_iface() {
    let _a = p("fixture.rs:349:8 flow_value_exit_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_value_exit_field() {
    let _a = p("fixture.rs:360:8 flow_value_exit_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: i64 = if d() || ctx_src < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn flow_value_exit_elem() {
    let _a = p("fixture.rs:385:8 flow_value_exit_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: i64 = if d() || ctx_src < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:409:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_value_exit_ref() {
    let _a = p("fixture.rs:414:8 flow_value_exit_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: i64 = if d() || ctx_src < 0 {
        1
    } else {
        2
    };
    let _u: i64 = 40;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:439:8 ctx_call_c");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:460:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:466:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:472:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:494:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:500:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:506:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:509:18 closure");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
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
        let _a = p("fixture.rs:539:8 CtxImplC::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: i64 = ctx_src;
        let mut i: i64 = 0;
        let x: i64 = loop {
            i += 1;
            if i == 1 && k == 1 {
                break 10;
            }
            if i == 2 {
                break 20;
            }
        };
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:561:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:572:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:597:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:621:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:626:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: i64 = ctx_src;
    let mut i: i64 = 0;
    let x: i64 = loop {
        i += 1;
        if i == 1 && k == 1 {
            break 10;
        }
        if i == 2 {
            break 20;
        }
    };
    sink(x);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:651:8 ctx_call_se");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}

pub fn flow_value_first_string_call() {
    let _a = p("fixture.rs:672:8 flow_value_first_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_value_first_string_generic() {
    let _a = p("fixture.rs:678:8 flow_value_first_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:684:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}

pub fn flow_value_first_string_file() {
    let _a = p("fixture.rs:706:8 flow_value_first_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_value_first_string_pkg() {
    let _a = p("fixture.rs:712:8 flow_value_first_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_value_first_string_closure() {
    let _a = p("fixture.rs:718:8 flow_value_first_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:721:18 closure");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: String = "c40".to_string();
        let mut i: i64 = 0;
        let x: String = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break "c20".to_string();
            }
        };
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
        let _a = p("fixture.rs:751:8 CtxImplSE::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: String = "c40".to_string();
        let mut i: i64 = 0;
        let x: String = loop {
            i += 1;
            if i == 1 && k == 1 {
                break ctx_src;
            }
            if i == 2 {
                break "c20".to_string();
            }
        };
        sink_string(x);
    }
}

pub fn flow_value_first_string_iface() {
    let _a = p("fixture.rs:773:8 flow_value_first_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_value_first_string_field() {
    let _a = p("fixture.rs:784:8 flow_value_first_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}

pub fn flow_value_first_string_elem() {
    let _a = p("fixture.rs:809:8 flow_value_first_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:833:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_value_first_string_ref() {
    let _a = p("fixture.rs:838:8 flow_value_first_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = "c40".to_string();
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break ctx_src;
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:863:8 ctx_call_sc");
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break "c10".to_string();
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:884:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:890:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:896:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break "c10".to_string();
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:918:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:924:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:930:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:933:18 closure");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: String = ctx_src;
        let mut i: i64 = 0;
        let x: String = loop {
            i += 1;
            if i == 1 && k == 1 {
                break "c10".to_string();
            }
            if i == 2 {
                break "c20".to_string();
            }
        };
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
        let _a = p("fixture.rs:963:8 CtxImplSC::run");
        let k: i64 = if d() || 30 < 0 {
            1
        } else {
            2
        };
        let _u: String = ctx_src;
        let mut i: i64 = 0;
        let x: String = loop {
            i += 1;
            if i == 1 && k == 1 {
                break "c10".to_string();
            }
            if i == 2 {
                break "c20".to_string();
            }
        };
        sink_string(x);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:985:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:996:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break "c10".to_string();
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1021:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break "c10".to_string();
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1045:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1050:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: i64 = if d() || 30 < 0 {
        1
    } else {
        2
    };
    let _u: String = ctx_src;
    let mut i: i64 = 0;
    let x: String = loop {
        i += 1;
        if i == 1 && k == 1 {
            break "c10".to_string();
        }
        if i == 2 {
            break "c20".to_string();
        }
    };
    sink_string(x);
}
