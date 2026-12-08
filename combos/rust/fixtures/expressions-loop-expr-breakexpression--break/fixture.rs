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
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_break_early_call() {
    let _a = p("fixture.rs:31:8 flow_break_early_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_break_early_generic() {
    let _a = p("fixture.rs:37:8 flow_break_early_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:43:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_break_early_file() {
    let _a = p("fixture.rs:60:8 flow_break_early_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_break_early_pkg() {
    let _a = p("fixture.rs:66:8 flow_break_early_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_break_early_closure() {
    let _a = p("fixture.rs:72:8 flow_break_early_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:75:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let mut x: i64;
        loop {
            x = ctx_src;
            if k {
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
        let _a = p("fixture.rs:100:8 CtxImplE::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = 40;
        let mut x: i64;
        loop {
            x = ctx_src;
            if k {
                break;
            }
            x = 20;
            break;
        }
        sink(x);
    }
}

pub fn flow_break_early_iface() {
    let _a = p("fixture.rs:117:8 flow_break_early_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_break_early_field() {
    let _a = p("fixture.rs:128:8 flow_break_early_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_break_early_elem() {
    let _a = p("fixture.rs:148:8 flow_break_early_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:167:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_break_early_ref() {
    let _a = p("fixture.rs:172:8 flow_break_early_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:192:8 ctx_call_i");
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_break_cond_call() {
    let _a = p("fixture.rs:208:8 flow_break_cond_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_break_cond_generic() {
    let _a = p("fixture.rs:214:8 flow_break_cond_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:220:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_break_cond_file() {
    let _a = p("fixture.rs:237:8 flow_break_cond_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_break_cond_pkg() {
    let _a = p("fixture.rs:243:8 flow_break_cond_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_break_cond_closure() {
    let _a = p("fixture.rs:249:8 flow_break_cond_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:252:18 closure");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let mut x: i64;
        loop {
            x = 10;
            if k {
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
        let _a = p("fixture.rs:277:8 CtxImplI::run");
        let k: bool = d() || ctx_src < 0;
        let _u: i64 = 40;
        let mut x: i64;
        loop {
            x = 10;
            if k {
                break;
            }
            x = 20;
            break;
        }
        sink(x);
    }
}

pub fn flow_break_cond_iface() {
    let _a = p("fixture.rs:294:8 flow_break_cond_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_break_cond_field() {
    let _a = p("fixture.rs:305:8 flow_break_cond_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn flow_break_cond_elem() {
    let _a = p("fixture.rs:325:8 flow_break_cond_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:344:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_break_cond_ref() {
    let _a = p("fixture.rs:349:8 flow_break_cond_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || ctx_src < 0;
    let _u: i64 = 40;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:369:8 ctx_call_c");
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:385:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:391:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:397:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:414:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:420:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:426:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:429:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let mut x: i64;
        loop {
            x = 10;
            if k {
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
        let _a = p("fixture.rs:454:8 CtxImplC::run");
        let k: bool = d() || 30 < 0;
        let _u: i64 = ctx_src;
        let mut x: i64;
        loop {
            x = 10;
            if k {
                break;
            }
            x = 20;
            break;
        }
        sink(x);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:471:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:482:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:502:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:521:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:526:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let _u: i64 = ctx_src;
    let mut x: i64;
    loop {
        x = 10;
        if k {
            break;
        }
        x = 20;
        break;
    }
    sink(x);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:546:8 ctx_call_se");
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn flow_break_early_string_call() {
    let _a = p("fixture.rs:562:8 flow_break_early_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_break_early_string_generic() {
    let _a = p("fixture.rs:568:8 flow_break_early_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:574:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn flow_break_early_string_file() {
    let _a = p("fixture.rs:591:8 flow_break_early_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_break_early_string_pkg() {
    let _a = p("fixture.rs:597:8 flow_break_early_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_break_early_string_closure() {
    let _a = p("fixture.rs:603:8 flow_break_early_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:606:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: String = "c40".to_string();
        let mut x: String;
        loop {
            x = ctx_src;
            if k {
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
        let _a = p("fixture.rs:631:8 CtxImplSE::run");
        let k: bool = d() || 30 < 0;
        let _u: String = "c40".to_string();
        let mut x: String;
        loop {
            x = ctx_src;
            if k {
                break;
            }
            x = "c20".to_string();
            break;
        }
        sink_string(x);
    }
}

pub fn flow_break_early_string_iface() {
    let _a = p("fixture.rs:648:8 flow_break_early_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_break_early_string_field() {
    let _a = p("fixture.rs:659:8 flow_break_early_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn flow_break_early_string_elem() {
    let _a = p("fixture.rs:679:8 flow_break_early_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:698:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_break_early_string_ref() {
    let _a = p("fixture.rs:703:8 flow_break_early_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let _u: String = "c40".to_string();
    let mut x: String;
    loop {
        x = ctx_src;
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:723:8 ctx_call_sc");
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    loop {
        x = "c10".to_string();
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:739:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:745:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:751:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    loop {
        x = "c10".to_string();
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:768:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:774:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:780:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:783:18 closure");
        let k: bool = d() || 30 < 0;
        let _u: String = ctx_src;
        let mut x: String;
        loop {
            x = "c10".to_string();
            if k {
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
        let _a = p("fixture.rs:808:8 CtxImplSC::run");
        let k: bool = d() || 30 < 0;
        let _u: String = ctx_src;
        let mut x: String;
        loop {
            x = "c10".to_string();
            if k {
                break;
            }
            x = "c20".to_string();
            break;
        }
        sink_string(x);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:825:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:836:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    loop {
        x = "c10".to_string();
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:856:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    loop {
        x = "c10".to_string();
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:875:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:880:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let k: bool = d() || 30 < 0;
    let _u: String = ctx_src;
    let mut x: String;
    loop {
        x = "c10".to_string();
        if k {
            break;
        }
        x = "c20".to_string();
        break;
    }
    sink_string(x);
}
