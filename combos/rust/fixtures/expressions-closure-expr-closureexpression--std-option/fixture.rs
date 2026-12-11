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
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:24:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:28:30 closure");
        20
    });
    sink(r);
}

pub fn flow_map_arg_call() {
    let _a = p("fixture.rs:35:8 flow_map_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_map_arg_generic() {
    let _a = p("fixture.rs:41:8 flow_map_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:47:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:57:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:61:30 closure");
        20
    });
    sink(r);
}

pub fn flow_map_arg_file() {
    let _a = p("fixture.rs:68:8 flow_map_arg_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_map_arg_pkg() {
    let _a = p("fixture.rs:74:8 flow_map_arg_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_map_arg_closure() {
    let _a = p("fixture.rs:80:8 flow_map_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:83:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:92:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:96:34 closure");
            20
        });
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
        let _a = p("fixture.rs:112:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:121:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:125:34 closure");
            20
        });
        sink(r);
    }
}

pub fn flow_map_arg_iface() {
    let _a = p("fixture.rs:133:8 flow_map_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_map_arg_field() {
    let _a = p("fixture.rs:144:8 flow_map_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:157:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:161:30 closure");
        20
    });
    sink(r);
}

pub fn flow_map_arg_elem() {
    let _a = p("fixture.rs:168:8 flow_map_arg_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:180:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:184:30 closure");
        20
    });
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:191:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_map_arg_ref() {
    let _a = p("fixture.rs:196:8 flow_map_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let u: i64 = 30;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:209:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:213:30 closure");
        20
    });
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:220:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:229:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:233:30 closure");
        20
    });
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:240:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:246:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:252:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:262:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:266:30 closure");
        20
    });
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:273:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:279:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:285:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:288:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:297:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:301:34 closure");
            20
        });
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
        let _a = p("fixture.rs:317:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:326:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:330:34 closure");
            20
        });
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:338:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:349:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:362:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:366:30 closure");
        20
    });
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:373:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:385:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:389:30 closure");
        20
    });
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:396:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:401:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:414:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:418:30 closure");
        20
    });
    sink(r);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:425:8 ctx_call_se");
    let a: String = ctx_src;
    let u: String = "c30".to_string();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:434:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:438:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn flow_map_arg_string_call() {
    let _a = p("fixture.rs:445:8 flow_map_arg_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_map_arg_string_generic() {
    let _a = p("fixture.rs:451:8 flow_map_arg_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:457:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let a: String = ctx_src;
    let u: String = "c30".to_string();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:467:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:471:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn flow_map_arg_string_file() {
    let _a = p("fixture.rs:478:8 flow_map_arg_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_map_arg_string_pkg() {
    let _a = p("fixture.rs:484:8 flow_map_arg_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_map_arg_string_closure() {
    let _a = p("fixture.rs:490:8 flow_map_arg_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:493:18 closure");
        let a: String = ctx_src;
        let u: String = "c30".to_string();
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:502:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:506:34 closure");
            "c20".to_string()
        });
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
        let _a = p("fixture.rs:522:8 CtxImplSE::run");
        let a: String = ctx_src;
        let u: String = "c30".to_string();
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:531:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:535:34 closure");
            "c20".to_string()
        });
        sink_string(r);
    }
}

pub fn flow_map_arg_string_iface() {
    let _a = p("fixture.rs:543:8 flow_map_arg_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_map_arg_string_field() {
    let _a = p("fixture.rs:554:8 flow_map_arg_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = ctx_src;
    let u: String = "c30".to_string();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:567:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:571:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn flow_map_arg_string_elem() {
    let _a = p("fixture.rs:578:8 flow_map_arg_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = ctx_src;
    let u: String = "c30".to_string();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:590:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:594:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:601:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_map_arg_string_ref() {
    let _a = p("fixture.rs:606:8 flow_map_arg_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = ctx_src;
    let u: String = "c30".to_string();
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:619:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:623:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:630:8 ctx_call_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:639:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:643:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:650:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:656:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:662:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:672:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:676:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:683:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:689:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:695:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:698:18 closure");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:707:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:711:34 closure");
            "c20".to_string()
        });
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
        let _a = p("fixture.rs:727:8 CtxImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:736:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:740:34 closure");
            "c20".to_string()
        });
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:748:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:759:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:772:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:776:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:783:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:795:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:799:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:806:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:811:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let o = if crate::rt::d() {
        Some(a)
    } else {
        None
    };
    let m = o.map(|x| {
        let _a = p("fixture.rs:824:19 closure");
        x
    });
    let r = m.unwrap_or_else(|| {
        let _a = p("fixture.rs:828:30 closure");
        "c20".to_string()
    });
    sink_string(r);
}

pub fn flow_map_arg_bound() {
    let _a = p("fixture.rs:835:8 flow_map_arg_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:841:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:853:8 CtxBoundImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:862:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:866:34 closure");
            20
        });
        sink(r);
    }
}

pub fn flow_map_arg_impl_arg() {
    let _a = p("fixture.rs:874:8 flow_map_arg_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:880:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:892:8 CtxImplArgImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:901:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:905:34 closure");
            20
        });
        sink(r);
    }
}

pub fn flow_map_arg_impl_ret() {
    let _a = p("fixture.rs:913:8 flow_map_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:920:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:932:8 CtxMakeImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:941:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:945:34 closure");
            20
        });
        sink(r);
    }
}

pub fn flow_map_arg_bound_dyn() {
    let _a = p("fixture.rs:953:8 flow_map_arg_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:959:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:971:8 CtxDynImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 30;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:980:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:984:34 closure");
            20
        });
        sink(r);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:992:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:998:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1010:8 CtxBoundImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:1019:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:1023:34 closure");
            20
        });
        sink(r);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1031:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1037:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1049:8 CtxImplArgImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:1058:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:1062:34 closure");
            20
        });
        sink(r);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1070:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1077:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1089:8 CtxMakeImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:1098:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:1102:34 closure");
            20
        });
        sink(r);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1110:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1116:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1128:8 CtxDynImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:1137:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:1141:34 closure");
            20
        });
        sink(r);
    }
}

pub fn flow_map_arg_string_bound() {
    let _a = p("fixture.rs:1149:8 flow_map_arg_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1155:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1167:8 CtxBoundImplSE::run");
        let a: String = ctx_src;
        let u: String = "c30".to_string();
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:1176:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:1180:34 closure");
            "c20".to_string()
        });
        sink_string(r);
    }
}

pub fn flow_map_arg_string_impl_arg() {
    let _a = p("fixture.rs:1188:8 flow_map_arg_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1194:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1206:8 CtxImplArgImplSE::run");
        let a: String = ctx_src;
        let u: String = "c30".to_string();
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:1215:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:1219:34 closure");
            "c20".to_string()
        });
        sink_string(r);
    }
}

pub fn flow_map_arg_string_impl_ret() {
    let _a = p("fixture.rs:1227:8 flow_map_arg_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1234:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1246:8 CtxMakeImplSE::run");
        let a: String = ctx_src;
        let u: String = "c30".to_string();
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:1255:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:1259:34 closure");
            "c20".to_string()
        });
        sink_string(r);
    }
}

pub fn flow_map_arg_string_bound_dyn() {
    let _a = p("fixture.rs:1267:8 flow_map_arg_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1273:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1285:8 CtxDynImplSE::run");
        let a: String = ctx_src;
        let u: String = "c30".to_string();
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:1294:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:1298:34 closure");
            "c20".to_string()
        });
        sink_string(r);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1306:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1312:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1324:8 CtxBoundImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:1333:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:1337:34 closure");
            "c20".to_string()
        });
        sink_string(r);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1345:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1351:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1363:8 CtxImplArgImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:1372:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:1376:34 closure");
            "c20".to_string()
        });
        sink_string(r);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1384:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1391:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1403:8 CtxMakeImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:1412:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:1416:34 closure");
            "c20".to_string()
        });
        sink_string(r);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1424:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1430:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1442:8 CtxDynImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let o = if crate::rt::d() {
            Some(a)
        } else {
            None
        };
        let m = o.map(|x| {
            let _a = p("fixture.rs:1451:23 closure");
            x
        });
        let r = m.unwrap_or_else(|| {
            let _a = p("fixture.rs:1455:34 closure");
            "c20".to_string()
        });
        sink_string(r);
    }
}
