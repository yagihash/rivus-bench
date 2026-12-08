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
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:22:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:26:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:31:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_item_first_call() {
    let _a = p("fixture.rs:38:8 flow_item_first_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_item_first_generic() {
    let _a = p("fixture.rs:44:8 flow_item_first_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:50:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:58:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:62:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:67:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_item_first_file() {
    let _a = p("fixture.rs:74:8 flow_item_first_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_item_first_pkg() {
    let _a = p("fixture.rs:80:8 flow_item_first_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_item_first_closure() {
    let _a = p("fixture.rs:86:8 flow_item_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:89:18 closure");
        let i1: i64 = ctx_src;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:96:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:100:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:105:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:121:8 CtxImplE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:128:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:132:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:137:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    }
}

pub fn flow_item_first_iface() {
    let _a = p("fixture.rs:145:8 flow_item_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_item_first_field() {
    let _a = p("fixture.rs:156:8 flow_item_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:167:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:171:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:176:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_item_first_elem() {
    let _a = p("fixture.rs:183:8 flow_item_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:193:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:197:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:202:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:209:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_item_first_ref() {
    let _a = p("fixture.rs:214:8 flow_item_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:225:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:229:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:234:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:241:8 ctx_call_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:248:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:252:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:257:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_filter_threshold_call() {
    let _a = p("fixture.rs:264:8 flow_filter_threshold_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_filter_threshold_generic() {
    let _a = p("fixture.rs:270:8 flow_filter_threshold_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:276:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:284:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:288:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:293:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_filter_threshold_file() {
    let _a = p("fixture.rs:300:8 flow_filter_threshold_file");
    let ctx_s = source();
    carrier_file::ctx_file_i(ctx_s);
}

pub fn flow_filter_threshold_pkg() {
    let _a = p("fixture.rs:306:8 flow_filter_threshold_pkg");
    let ctx_s = source();
    ext::ctx_pkg_i(ctx_s);
}

pub fn flow_filter_threshold_closure() {
    let _a = p("fixture.rs:312:8 flow_filter_threshold_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:315:18 closure");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:322:30 closure");
            ctx_src < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:326:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:331:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    };
    ctx_cl();
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64);
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:347:8 CtxImplI::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:354:30 closure");
            ctx_src < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:358:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:363:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    }
}

pub fn flow_filter_threshold_iface() {
    let _a = p("fixture.rs:371:8 flow_filter_threshold_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_filter_threshold_field() {
    let _a = p("fixture.rs:382:8 flow_filter_threshold_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:393:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:397:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:402:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_filter_threshold_elem() {
    let _a = p("fixture.rs:409:8 flow_filter_threshold_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:419:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:423:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:428:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:435:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_filter_threshold_ref() {
    let _a = p("fixture.rs:440:8 flow_filter_threshold_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_i(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:451:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:455:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:460:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:467:8 ctx_call_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:474:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:478:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:483:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:490:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:496:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:502:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:510:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:514:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:519:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:526:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:532:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:538:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:541:18 closure");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:548:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:552:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:557:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:573:8 CtxImplC::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:580:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:584:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:589:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:597:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:608:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:619:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:623:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:628:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:635:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:645:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:649:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:654:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:661:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:666:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:677:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:681:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:686:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:693:8 ctx_call_se");
    let i1: String = ctx_src;
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = "c40".to_string();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:700:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:704:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:709:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn flow_item_first_string_call() {
    let _a = p("fixture.rs:716:8 flow_item_first_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_item_first_string_generic() {
    let _a = p("fixture.rs:722:8 flow_item_first_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:728:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let i1: String = ctx_src;
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = "c40".to_string();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:736:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:740:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:745:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn flow_item_first_string_file() {
    let _a = p("fixture.rs:752:8 flow_item_first_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_item_first_string_pkg() {
    let _a = p("fixture.rs:758:8 flow_item_first_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_item_first_string_closure() {
    let _a = p("fixture.rs:764:8 flow_item_first_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:767:18 closure");
        let i1: String = ctx_src;
        let i2: String = "c30".to_string();
        let items: [String; 2] = [i1, i2];
        let u: String = "c40".to_string();
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:774:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:778:31 closure");
            x.clone()
        });
        let z: String = String::new();
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:783:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink_string(total);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:799:8 CtxImplSE::run");
        let i1: String = ctx_src;
        let i2: String = "c30".to_string();
        let items: [String; 2] = [i1, i2];
        let u: String = "c40".to_string();
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:806:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:810:31 closure");
            x.clone()
        });
        let z: String = String::new();
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:815:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink_string(total);
    }
}

pub fn flow_item_first_string_iface() {
    let _a = p("fixture.rs:823:8 flow_item_first_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_item_first_string_field() {
    let _a = p("fixture.rs:834:8 flow_item_first_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let i1: String = ctx_src;
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = "c40".to_string();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:845:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:849:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:854:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn flow_item_first_string_elem() {
    let _a = p("fixture.rs:861:8 flow_item_first_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let i1: String = ctx_src;
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = "c40".to_string();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:871:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:875:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:880:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:887:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_item_first_string_ref() {
    let _a = p("fixture.rs:892:8 flow_item_first_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let i1: String = ctx_src;
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = "c40".to_string();
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:903:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:907:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:912:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:919:8 ctx_call_sc");
    let i1: String = "c20".to_string();
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:926:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:930:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:935:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:942:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:948:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:954:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let i1: String = "c20".to_string();
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:962:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:966:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:971:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:978:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:984:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:990:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:993:18 closure");
        let i1: String = "c20".to_string();
        let i2: String = "c30".to_string();
        let items: [String; 2] = [i1, i2];
        let u: String = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:1000:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:1004:31 closure");
            x.clone()
        });
        let z: String = String::new();
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:1009:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink_string(total);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1025:8 CtxImplSC::run");
        let i1: String = "c20".to_string();
        let i2: String = "c30".to_string();
        let items: [String; 2] = [i1, i2];
        let u: String = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:1032:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:1036:31 closure");
            x.clone()
        });
        let z: String = String::new();
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:1041:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink_string(total);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1049:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1060:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let i1: String = "c20".to_string();
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:1071:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:1075:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:1080:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1087:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let i1: String = "c20".to_string();
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:1097:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:1101:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:1106:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1113:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1118:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let i1: String = "c20".to_string();
    let i2: String = "c30".to_string();
    let items: [String; 2] = [i1, i2];
    let u: String = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:1129:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:1133:27 closure");
        x.clone()
    });
    let z: String = String::new();
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:1138:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink_string(total);
}
