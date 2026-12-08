use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    total
}

pub fn flow_item_first_call() {
    let _a = p("fixture.rs:38:8 flow_item_first_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_item_first_generic() {
    let _a = p("fixture.rs:45:8 flow_item_first_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:52:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:60:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:64:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:69:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn flow_item_first_file() {
    let _a = p("fixture.rs:76:8 flow_item_first_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_item_first_pkg() {
    let _a = p("fixture.rs:83:8 flow_item_first_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_item_first_closure() {
    let _a = p("fixture.rs:90:8 flow_item_first_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:93:18 closure");
        let i1: i64 = ctx_src;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:100:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:104:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:109:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        total
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:126:8 CtxImplE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:133:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:137:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:142:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        total
    }
}

pub fn flow_item_first_iface() {
    let _a = p("fixture.rs:150:8 flow_item_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:163:8 CtxBoxE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:170:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:174:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:179:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        self.f = total;
    }
}

pub fn flow_item_first_field() {
    let _a = p("fixture.rs:187:8 flow_item_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:196:8 ctx_elem_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:203:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:207:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:212:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    [total]
}

pub fn flow_item_first_elem() {
    let _a = p("fixture.rs:219:8 flow_item_first_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:227:8 ctx_out_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:234:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:238:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:243:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    *ctx_o = total;
}

pub fn flow_item_first_ref() {
    let _a = p("fixture.rs:250:8 flow_item_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:259:8 ctx_call_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:266:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:270:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:275:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn flow_filter_threshold_call() {
    let _a = p("fixture.rs:282:8 flow_filter_threshold_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_filter_threshold_generic() {
    let _a = p("fixture.rs:289:8 flow_filter_threshold_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:296:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:304:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:308:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:313:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn flow_filter_threshold_file() {
    let _a = p("fixture.rs:320:8 flow_filter_threshold_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_filter_threshold_pkg() {
    let _a = p("fixture.rs:327:8 flow_filter_threshold_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_filter_threshold_closure() {
    let _a = p("fixture.rs:334:8 flow_filter_threshold_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:337:18 closure");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:344:30 closure");
            ctx_src < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:348:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:353:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        total
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerI {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplI;

impl CtxRunnerI for CtxImplI {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:370:8 CtxImplI::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:377:30 closure");
            ctx_src < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:381:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:386:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        total
    }
}

pub fn flow_filter_threshold_iface() {
    let _a = p("fixture.rs:394:8 flow_filter_threshold_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerI = &CtxImplI;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxI {
    f: i64,
}

impl CtxBoxI {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:407:8 CtxBoxI::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:414:30 closure");
            ctx_src < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:418:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:423:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        self.f = total;
    }
}

pub fn flow_filter_threshold_field() {
    let _a = p("fixture.rs:431:8 flow_filter_threshold_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:440:8 ctx_elem_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:447:26 closure");
        ctx_src < 25 && **x == **x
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
    [total]
}

pub fn flow_filter_threshold_elem() {
    let _a = p("fixture.rs:463:8 flow_filter_threshold_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:471:8 ctx_out_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:478:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:482:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:487:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    *ctx_o = total;
}

pub fn flow_filter_threshold_ref() {
    let _a = p("fixture.rs:494:8 flow_filter_threshold_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:503:8 ctx_call_c");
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
    total
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:526:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:533:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:540:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:548:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:552:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:557:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:564:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:571:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:578:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:581:18 closure");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:588:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:592:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:597:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        total
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:614:8 CtxImplC::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:621:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:625:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:630:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        total
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:638:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:651:8 CtxBoxC::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:658:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:662:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:667:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        self.f = total;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:675:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:684:8 ctx_elem_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:691:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:695:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:700:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    [total]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:707:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:715:8 ctx_out_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:722:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:726:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:731:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    *ctx_o = total;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:738:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
