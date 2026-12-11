use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn flow_expansion_arg_call() {
    let _a = p("fixture.rs:34:8 flow_expansion_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_expansion_arg_generic() {
    let _a = p("fixture.rs:40:8 flow_expansion_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:46:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn flow_expansion_arg_file() {
    let _a = p("fixture.rs:66:8 flow_expansion_arg_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_expansion_arg_pkg() {
    let _a = p("fixture.rs:72:8 flow_expansion_arg_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_expansion_arg_closure() {
    let _a = p("fixture.rs:78:8 flow_expansion_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:81:18 closure");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let r = twice!(x);
        let q = first!(r, y);
        sink(q);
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
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let r = twice!(x);
        let q = first!(r, y);
        sink(q);
    }
}

pub fn flow_expansion_arg_iface() {
    let _a = p("fixture.rs:129:8 flow_expansion_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_expansion_arg_field() {
    let _a = p("fixture.rs:140:8 flow_expansion_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn flow_expansion_arg_elem() {
    let _a = p("fixture.rs:163:8 flow_expansion_arg_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:185:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_expansion_arg_ref() {
    let _a = p("fixture.rs:190:8 flow_expansion_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = ctx_src;
    let y: i64 = 20;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:213:8 ctx_call_c");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:232:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:238:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:244:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:264:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:270:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:276:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:279:18 closure");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        sink(q);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:307:8 CtxImplC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        sink(q);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:327:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:338:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:361:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:383:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:388:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: i64 = 10;
    let y: i64 = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    sink(q);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:411:8 ctx_call_se");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let r = twice!(x);
    let q = first!(r, y);
    sink_string(q);
}

pub fn flow_expansion_arg_string_call() {
    let _a = p("fixture.rs:430:8 flow_expansion_arg_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_expansion_arg_string_generic() {
    let _a = p("fixture.rs:436:8 flow_expansion_arg_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:442:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let r = twice!(x);
    let q = first!(r, y);
    sink_string(q);
}

pub fn flow_expansion_arg_string_file() {
    let _a = p("fixture.rs:462:8 flow_expansion_arg_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_expansion_arg_string_pkg() {
    let _a = p("fixture.rs:468:8 flow_expansion_arg_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_expansion_arg_string_closure() {
    let _a = p("fixture.rs:474:8 flow_expansion_arg_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:477:18 closure");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let r = twice!(x);
        let q = first!(r, y);
        sink_string(q);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:505:8 CtxImplSE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let r = twice!(x);
        let q = first!(r, y);
        sink_string(q);
    }
}

pub fn flow_expansion_arg_string_iface() {
    let _a = p("fixture.rs:525:8 flow_expansion_arg_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_expansion_arg_string_field() {
    let _a = p("fixture.rs:536:8 flow_expansion_arg_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let r = twice!(x);
    let q = first!(r, y);
    sink_string(q);
}

pub fn flow_expansion_arg_string_elem() {
    let _a = p("fixture.rs:559:8 flow_expansion_arg_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let r = twice!(x);
    let q = first!(r, y);
    sink_string(q);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:581:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_expansion_arg_string_ref() {
    let _a = p("fixture.rs:586:8 flow_expansion_arg_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: String = ctx_src;
    let y: String = "c20".to_string();
    let r = twice!(x);
    let q = first!(r, y);
    sink_string(q);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:609:8 ctx_call_sc");
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    sink_string(q);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:628:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:634:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:640:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    sink_string(q);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:660:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:666:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:672:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:675:18 closure");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        sink_string(q);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:703:8 CtxImplSC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        sink_string(q);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:723:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:734:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    sink_string(q);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:757:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    sink_string(q);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:779:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:784:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    macro_rules! twice {
        ($e:expr) => { {
            let a = $e.clone();
            let b = $e.clone();
            a + &b
        } };
    }
    macro_rules! first {
        ($a:expr, $b:expr) => { $a };
    }
    let x: String = "c10".to_string();
    let y: String = ctx_src;
    let r = twice!(x);
    let q = first!(r, y);
    sink_string(q);
}

pub fn flow_expansion_arg_bound() {
    let _a = p("fixture.rs:807:8 flow_expansion_arg_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:813:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:825:8 CtxBoundImplE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let r = twice!(x);
        let q = first!(r, y);
        sink(q);
    }
}

pub fn flow_expansion_arg_impl_arg() {
    let _a = p("fixture.rs:845:8 flow_expansion_arg_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:851:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:863:8 CtxImplArgImplE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let r = twice!(x);
        let q = first!(r, y);
        sink(q);
    }
}

pub fn flow_expansion_arg_impl_ret() {
    let _a = p("fixture.rs:883:8 flow_expansion_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:890:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:902:8 CtxMakeImplE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let r = twice!(x);
        let q = first!(r, y);
        sink(q);
    }
}

pub fn flow_expansion_arg_bound_dyn() {
    let _a = p("fixture.rs:922:8 flow_expansion_arg_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:928:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:940:8 CtxDynImplE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let r = twice!(x);
        let q = first!(r, y);
        sink(q);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:960:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:966:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:978:8 CtxBoundImplC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        sink(q);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:998:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1004:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1016:8 CtxImplArgImplC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        sink(q);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1036:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1043:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1055:8 CtxMakeImplC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        sink(q);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1075:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1081:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1093:8 CtxDynImplC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        sink(q);
    }
}

pub fn flow_expansion_arg_string_bound() {
    let _a = p("fixture.rs:1113:8 flow_expansion_arg_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1119:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1131:8 CtxBoundImplSE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let r = twice!(x);
        let q = first!(r, y);
        sink_string(q);
    }
}

pub fn flow_expansion_arg_string_impl_arg() {
    let _a = p("fixture.rs:1151:8 flow_expansion_arg_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1157:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1169:8 CtxImplArgImplSE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let r = twice!(x);
        let q = first!(r, y);
        sink_string(q);
    }
}

pub fn flow_expansion_arg_string_impl_ret() {
    let _a = p("fixture.rs:1189:8 flow_expansion_arg_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1196:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1208:8 CtxMakeImplSE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let r = twice!(x);
        let q = first!(r, y);
        sink_string(q);
    }
}

pub fn flow_expansion_arg_string_bound_dyn() {
    let _a = p("fixture.rs:1228:8 flow_expansion_arg_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1234:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1246:8 CtxDynImplSE::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: String = ctx_src;
        let y: String = "c20".to_string();
        let r = twice!(x);
        let q = first!(r, y);
        sink_string(q);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1266:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1272:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1284:8 CtxBoundImplSC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        sink_string(q);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1304:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1310:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1322:8 CtxImplArgImplSC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        sink_string(q);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1342:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1349:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1361:8 CtxMakeImplSC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        sink_string(q);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1381:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1387:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1399:8 CtxDynImplSC::run");
        macro_rules! twice {
            ($e:expr) => { {
                let a = $e.clone();
                let b = $e.clone();
                a + &b
            } };
        }
        macro_rules! first {
            ($a:expr, $b:expr) => { $a };
        }
        let x: String = "c10".to_string();
        let y: String = ctx_src;
        let r = twice!(x);
        let q = first!(r, y);
        sink_string(q);
    }
}
