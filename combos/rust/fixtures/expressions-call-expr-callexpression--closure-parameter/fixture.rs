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
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:17:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:23:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink(r);
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:31:8 flow_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:37:8 flow_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:43:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:46:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:52:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink(r);
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:60:8 flow_arg_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:66:8 flow_arg_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:72:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:75:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:77:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
            let _a = p("fixture.rs:83:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink(r);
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
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:102:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
            let _a = p("fixture.rs:108:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink(r);
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:117:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:128:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:134:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:140:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink(r);
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:148:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:153:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:159:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:167:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:172:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:178:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:184:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:192:8 ctx_call_c");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:194:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:200:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:208:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:214:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:220:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:223:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:229:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:237:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:243:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:249:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:252:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:254:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
            let _a = p("fixture.rs:260:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:277:8 CtxImplC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:279:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
            let _a = p("fixture.rs:285:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:294:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:305:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:311:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:317:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:325:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:330:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:336:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:344:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:349:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:355:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let apply = |f: fn(i64, i64) -> i64, x: i64, y: i64| {
        let _a = p("fixture.rs:361:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink(r);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:369:8 ctx_call_se");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:371:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let apply = |f: fn(String, String) -> String, x: String, y: String| {
        let _a = p("fixture.rs:377:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink_string(r);
}

pub fn flow_arg_string_call() {
    let _a = p("fixture.rs:385:8 flow_arg_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_arg_string_generic() {
    let _a = p("fixture.rs:391:8 flow_arg_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:397:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:400:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let apply = |f: fn(String, String) -> String, x: String, y: String| {
        let _a = p("fixture.rs:406:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink_string(r);
}

pub fn flow_arg_string_file() {
    let _a = p("fixture.rs:414:8 flow_arg_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_arg_string_pkg() {
    let _a = p("fixture.rs:420:8 flow_arg_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_arg_string_closure() {
    let _a = p("fixture.rs:426:8 flow_arg_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:429:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:431:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let apply = |f: fn(String, String) -> String, x: String, y: String| {
            let _a = p("fixture.rs:437:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:454:8 CtxImplSE::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:456:12 ov_first");
            a
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let apply = |f: fn(String, String) -> String, x: String, y: String| {
            let _a = p("fixture.rs:462:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink_string(r);
    }
}

pub fn flow_arg_string_iface() {
    let _a = p("fixture.rs:471:8 flow_arg_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_arg_string_field() {
    let _a = p("fixture.rs:482:8 flow_arg_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:488:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let apply = |f: fn(String, String) -> String, x: String, y: String| {
        let _a = p("fixture.rs:494:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink_string(r);
}

pub fn flow_arg_string_elem() {
    let _a = p("fixture.rs:502:8 flow_arg_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:507:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let apply = |f: fn(String, String) -> String, x: String, y: String| {
        let _a = p("fixture.rs:513:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink_string(r);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:521:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_arg_string_ref() {
    let _a = p("fixture.rs:526:8 flow_arg_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:532:8 ov_first");
        a
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let apply = |f: fn(String, String) -> String, x: String, y: String| {
        let _a = p("fixture.rs:538:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink_string(r);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:546:8 ctx_call_sc");
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:548:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let apply = |f: fn(String, String) -> String, x: String, y: String| {
        let _a = p("fixture.rs:554:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:562:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:568:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:574:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:577:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let apply = |f: fn(String, String) -> String, x: String, y: String| {
        let _a = p("fixture.rs:583:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:591:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:597:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:603:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:606:18 closure");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:608:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let apply = |f: fn(String, String) -> String, x: String, y: String| {
            let _a = p("fixture.rs:614:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:631:8 CtxImplSC::run");
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:633:12 ov_first");
            a
        }
        let a: String = "c10".to_string();
        let b: String = ctx_src;
        let apply = |f: fn(String, String) -> String, x: String, y: String| {
            let _a = p("fixture.rs:639:21 closure");
            f(x, y)
        };
        let r = apply(ov_first, a, b);
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:648:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:659:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:665:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let apply = |f: fn(String, String) -> String, x: String, y: String| {
        let _a = p("fixture.rs:671:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink_string(r);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:679:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:684:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let apply = |f: fn(String, String) -> String, x: String, y: String| {
        let _a = p("fixture.rs:690:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink_string(r);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:698:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:703:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:709:8 ov_first");
        a
    }
    let a: String = "c10".to_string();
    let b: String = ctx_src;
    let apply = |f: fn(String, String) -> String, x: String, y: String| {
        let _a = p("fixture.rs:715:17 closure");
        f(x, y)
    };
    let r = apply(ov_first, a, b);
    sink_string(r);
}
