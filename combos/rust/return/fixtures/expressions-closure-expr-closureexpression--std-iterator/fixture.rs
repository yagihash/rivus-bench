use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    total
}

pub fn flow_item_first_call() {
    let _a = p("fixture.rs:35:8 flow_item_first_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_item_first_generic() {
    let _a = p("fixture.rs:42:8 flow_item_first_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:49:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:57:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:61:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:66:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn flow_item_first_closure() {
    let _a = p("fixture.rs:73:8 flow_item_first_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:76:18 closure");
        let i1: i64 = ctx_src;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:83:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:87:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:92:36 closure");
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
        let _a = p("fixture.rs:109:8 CtxImplE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:116:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:120:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:125:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        total
    }
}

pub fn flow_item_first_iface() {
    let _a = p("fixture.rs:133:8 flow_item_first_iface");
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
        let _a = p("fixture.rs:146:8 CtxBoxE::run");
        let i1: i64 = ctx_src;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:153:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:157:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:162:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        self.f = total;
    }
}

pub fn flow_item_first_field() {
    let _a = p("fixture.rs:170:8 flow_item_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:179:8 ctx_elem_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:186:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:190:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:195:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    [total]
}

pub fn flow_item_first_elem() {
    let _a = p("fixture.rs:202:8 flow_item_first_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:210:8 ctx_out_e");
    let i1: i64 = ctx_src;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:217:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:221:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:226:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    *ctx_o = total;
}

pub fn flow_item_first_ref() {
    let _a = p("fixture.rs:233:8 flow_item_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_i(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:242:8 ctx_call_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:249:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:253:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:258:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn flow_filter_threshold_call() {
    let _a = p("fixture.rs:265:8 flow_filter_threshold_call");
    let ctx_s = source();
    let ctx_r = ctx_call_i(ctx_s);
    sink(ctx_r);
}

pub fn flow_filter_threshold_generic() {
    let _a = p("fixture.rs:272:8 flow_filter_threshold_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_i(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_i<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:279:8 ctx_gen_i");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:287:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:291:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:296:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn flow_filter_threshold_closure() {
    let _a = p("fixture.rs:303:8 flow_filter_threshold_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:306:18 closure");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:313:30 closure");
            ctx_src < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:317:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:322:36 closure");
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
        let _a = p("fixture.rs:339:8 CtxImplI::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:346:30 closure");
            ctx_src < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:350:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:355:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        total
    }
}

pub fn flow_filter_threshold_iface() {
    let _a = p("fixture.rs:363:8 flow_filter_threshold_iface");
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
        let _a = p("fixture.rs:376:8 CtxBoxI::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = 40;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:383:30 closure");
            ctx_src < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:387:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:392:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        self.f = total;
    }
}

pub fn flow_filter_threshold_field() {
    let _a = p("fixture.rs:400:8 flow_filter_threshold_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxI { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_i(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:409:8 ctx_elem_i");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = 40;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:416:26 closure");
        ctx_src < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:420:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:425:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    [total]
}

pub fn flow_filter_threshold_elem() {
    let _a = p("fixture.rs:432:8 flow_filter_threshold_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_i(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_i(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:440:8 ctx_out_i");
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
    *ctx_o = total;
}

pub fn flow_filter_threshold_ref() {
    let _a = p("fixture.rs:463:8 flow_filter_threshold_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_i(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:472:8 ctx_call_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:479:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:483:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:488:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:495:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:502:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:509:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:517:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:521:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:526:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    total
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:533:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:536:18 closure");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:543:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:547:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:552:36 closure");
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
        let _a = p("fixture.rs:569:8 CtxImplC::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:576:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:580:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:585:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        total
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:593:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:606:8 CtxBoxC::run");
        let i1: i64 = 20;
        let i2: i64 = 30;
        let items: [i64; 2] = [i1, i2];
        let u: i64 = ctx_src;
        let it = items.iter();
        let kept = it.filter(|x| {
            let _a = p("fixture.rs:613:30 closure");
            10 < 25 && **x == **x
        });
        let mapped = kept.map(|x| {
            let _a = p("fixture.rs:617:31 closure");
            x.clone()
        });
        let z: i64 = 0;
        let total = mapped.fold(z, |acc, x| {
            let _a = p("fixture.rs:622:36 closure");
            if crate::rt::d() { acc } else { x }
        });
        self.f = total;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:630:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:639:8 ctx_elem_c");
    let i1: i64 = 20;
    let i2: i64 = 30;
    let items: [i64; 2] = [i1, i2];
    let u: i64 = ctx_src;
    let it = items.iter();
    let kept = it.filter(|x| {
        let _a = p("fixture.rs:646:26 closure");
        10 < 25 && **x == **x
    });
    let mapped = kept.map(|x| {
        let _a = p("fixture.rs:650:27 closure");
        x.clone()
    });
    let z: i64 = 0;
    let total = mapped.fold(z, |acc, x| {
        let _a = p("fixture.rs:655:32 closure");
        if crate::rt::d() { acc } else { x }
    });
    [total]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:662:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:670:8 ctx_out_c");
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
    *ctx_o = total;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:693:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
