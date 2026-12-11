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

pub fn flow_value_first_bound() {
    let _a = p("fixture.rs:1075:8 flow_value_first_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1081:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1093:8 CtxBoundImplE::run");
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

pub fn flow_value_first_impl_arg() {
    let _a = p("fixture.rs:1115:8 flow_value_first_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1121:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1133:8 CtxImplArgImplE::run");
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

pub fn flow_value_first_impl_ret() {
    let _a = p("fixture.rs:1155:8 flow_value_first_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1162:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1174:8 CtxMakeImplE::run");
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

pub fn flow_value_first_bound_dyn() {
    let _a = p("fixture.rs:1196:8 flow_value_first_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1202:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1214:8 CtxDynImplE::run");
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

pub fn flow_value_exit_bound() {
    let _a = p("fixture.rs:1236:8 flow_value_exit_bound");
    let ctx_s = source();
    ctx_bound_i(&CtxBoundImplI, ctx_s);
}

fn ctx_bound_i<CtxT: CtxBoundI>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1242:4 ctx_bound_i");
    ctx_r.run(ctx_p);
}

trait CtxBoundI {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplI;

impl CtxBoundI for CtxBoundImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1254:8 CtxBoundImplI::run");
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

pub fn flow_value_exit_impl_arg() {
    let _a = p("fixture.rs:1276:8 flow_value_exit_impl_arg");
    let ctx_s = source();
    ctx_implarg_i(&CtxImplArgImplI, ctx_s);
}

fn ctx_implarg_i(ctx_r: &impl CtxImplArgI, ctx_p: i64) {
    let _a = p("fixture.rs:1282:4 ctx_implarg_i");
    ctx_r.run(ctx_p);
}

trait CtxImplArgI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplI;

impl CtxImplArgI for CtxImplArgImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1294:8 CtxImplArgImplI::run");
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

pub fn flow_value_exit_impl_ret() {
    let _a = p("fixture.rs:1316:8 flow_value_exit_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_i();
    ctx_r.run(ctx_s);
}

fn ctx_make_i() -> impl CtxMakeI {
    let _a = p("fixture.rs:1323:4 ctx_make_i");
    CtxMakeImplI
}

trait CtxMakeI {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplI;

impl CtxMakeI for CtxMakeImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1335:8 CtxMakeImplI::run");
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

pub fn flow_value_exit_bound_dyn() {
    let _a = p("fixture.rs:1357:8 flow_value_exit_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_i(&CtxDynImplI, ctx_s);
}

fn ctx_dynarg_i(ctx_r: &dyn CtxDynI, ctx_p: i64) {
    let _a = p("fixture.rs:1363:4 ctx_dynarg_i");
    ctx_r.run(ctx_p);
}

trait CtxDynI {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplI;

impl CtxDynI for CtxDynImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1375:8 CtxDynImplI::run");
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

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1397:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1403:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1415:8 CtxBoundImplC::run");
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

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1437:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1443:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1455:8 CtxImplArgImplC::run");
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

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1477:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1484:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1496:8 CtxMakeImplC::run");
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

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1518:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1524:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1536:8 CtxDynImplC::run");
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

pub fn flow_value_first_string_bound() {
    let _a = p("fixture.rs:1558:8 flow_value_first_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1564:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1576:8 CtxBoundImplSE::run");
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

pub fn flow_value_first_string_impl_arg() {
    let _a = p("fixture.rs:1598:8 flow_value_first_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1604:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1616:8 CtxImplArgImplSE::run");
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

pub fn flow_value_first_string_impl_ret() {
    let _a = p("fixture.rs:1638:8 flow_value_first_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1645:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1657:8 CtxMakeImplSE::run");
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

pub fn flow_value_first_string_bound_dyn() {
    let _a = p("fixture.rs:1679:8 flow_value_first_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1685:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1697:8 CtxDynImplSE::run");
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

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1719:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1725:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1737:8 CtxBoundImplSC::run");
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

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1759:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1765:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1777:8 CtxImplArgImplSC::run");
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

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1799:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1806:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1818:8 CtxMakeImplSC::run");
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

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1840:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1846:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1858:8 CtxDynImplSC::run");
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
