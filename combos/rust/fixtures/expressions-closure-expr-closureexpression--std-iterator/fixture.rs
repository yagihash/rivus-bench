use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:19:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:23:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:28:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_item_first_call() {
    let _a = p("fixture.rs:35:8 flow_item_first_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_item_first_generic() {
    let _a = p("fixture.rs:41:8 flow_item_first_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:47:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:55:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:59:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:64:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_item_first_closure() {
    let _a = p("fixture.rs:71:8 flow_item_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:74:18 closure");
        let i1: i64 = ctx_src;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:81:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:85:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:90:36 closure");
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
        let _a = p("fixture.rs:106:8 CtxImplE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:113:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:117:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:122:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    }
}

pub fn flow_item_first_iface() {
    let _a = p("fixture.rs:130:8 flow_item_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_item_first_field() {
    let _a = p("fixture.rs:141:8 flow_item_first_field");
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
        let _a = p("fixture.rs:152:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:156:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:161:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_item_first_elem() {
    let _a = p("fixture.rs:168:8 flow_item_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:178:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:182:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:187:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:194:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_item_first_ref() {
    let _a = p("fixture.rs:199:8 flow_item_first_ref");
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
        let _a = p("fixture.rs:210:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:214:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:219:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_call_i(ctx_src: i64) {
    let _a = p("fixture.rs:226:8 ctx_call_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:233:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:237:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:242:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_filter_threshold_call() {
    let _a = p("fixture.rs:249:8 flow_filter_threshold_call");
    let ctx_s = source();
    ctx_call_i(ctx_s);
}

pub fn flow_filter_threshold_generic() {
    let _a = p("fixture.rs:255:8 flow_filter_threshold_generic");
    let ctx_s = source();
    ctx_gen_i(ctx_s);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:261:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:269:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:273:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:278:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_filter_threshold_closure() {
    let _a = p("fixture.rs:285:8 flow_filter_threshold_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:288:18 closure");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:295:30 closure");
            ctx_src < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:299:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:304:36 closure");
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
        let _a = p("fixture.rs:320:8 CtxImplI::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:327:30 closure");
            ctx_src < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:331:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:336:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    }
}

pub fn flow_filter_threshold_iface() {
    let _a = p("fixture.rs:344:8 flow_filter_threshold_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    ctx_r.run(ctx_s);
}

struct CtxBoxI {
    f: i64,
}

pub fn flow_filter_threshold_field() {
    let _a = p("fixture.rs:355:8 flow_filter_threshold_field");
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
        let _a = p("fixture.rs:366:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:370:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:375:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn flow_filter_threshold_elem() {
    let _a = p("fixture.rs:382:8 flow_filter_threshold_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:392:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:396:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:401:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_store_i(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:408:8 ctx_store_i");
    *ctx_p = ctx_v;
}

pub fn flow_filter_threshold_ref() {
    let _a = p("fixture.rs:413:8 flow_filter_threshold_ref");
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
        let _a = p("fixture.rs:424:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:428:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:433:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:440:8 ctx_call_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:447:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:451:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:456:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:463:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:469:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:475:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:483:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:487:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:492:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:499:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:502:18 closure");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:509:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:513:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:518:36 closure");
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
        let _a = p("fixture.rs:534:8 CtxImplC::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:541:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:545:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:550:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        sink(total);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:558:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:569:8 ctrl_1_field");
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
        let _a = p("fixture.rs:580:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:584:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:589:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:596:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:606:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:610:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:615:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:622:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:627:8 ctrl_1_ref");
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
        let _a = p("fixture.rs:638:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:642:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:647:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    sink(total);
}
