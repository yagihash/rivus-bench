use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:18:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:33:8 flow_arg_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:40:8 flow_arg_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:47:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:51:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:66:8 flow_arg_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:73:8 flow_arg_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:80:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:83:18 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:86:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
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
        let _a = p("fixture.rs:111:8 CtxImplE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:114:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:130:8 flow_arg_iface");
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
        let _a = p("fixture.rs:143:8 CtxBoxE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:146:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        self.f = ctx_res;
    }
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:162:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:171:8 ctx_elem_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:174:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    [ctx_res]
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:189:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:197:8 ctx_out_e");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:200:8 ov_first");
        a
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    *ctx_o = ctx_res;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:215:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:224:8 ctx_call_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:227:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:242:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:249:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:256:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:260:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    ctx_res
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:275:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:282:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:289:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:292:18 closure");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:295:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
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
        let _a = p("fixture.rs:320:8 CtxImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:323:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:339:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:352:8 CtxBoxC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:355:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        self.f = ctx_res;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:371:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:380:8 ctx_elem_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:383:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    [ctx_res]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:398:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:406:8 ctx_out_c");
    #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
    fn ov_first<T>(a: T, _b: T) -> T {
        let _a = p("fixture.rs:409:8 ov_first");
        a
    }
    let a: i64 = 10;
    let b: i64 = ctx_src;
    let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
    for f in fs {
        let r = f(a, b);
        ctx_res = r;
        break;
    }
    *ctx_o = ctx_res;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:424:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn flow_arg_bound() {
    let _a = p("fixture.rs:433:8 flow_arg_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:440:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:452:8 CtxBoundImplE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:455:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    }
}

pub fn flow_arg_impl_arg() {
    let _a = p("fixture.rs:471:8 flow_arg_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:478:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:490:8 CtxImplArgImplE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:493:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    }
}

pub fn flow_arg_impl_ret() {
    let _a = p("fixture.rs:509:8 flow_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:517:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:529:8 CtxMakeImplE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:532:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    }
}

pub fn flow_arg_bound_dyn() {
    let _a = p("fixture.rs:548:8 flow_arg_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:555:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:567:8 CtxDynImplE::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:570:12 ov_first");
            a
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:586:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:593:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:605:8 CtxBoundImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:608:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:624:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:631:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:643:8 CtxImplArgImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:646:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:662:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:670:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:682:8 CtxMakeImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:685:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:701:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:708:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:720:8 CtxDynImplC::run");
        #[allow(unused_assignments)] let mut ctx_res: i64 = 0;
        fn ov_first<T>(a: T, _b: T) -> T {
            let _a = p("fixture.rs:723:12 ov_first");
            a
        }
        let a: i64 = 10;
        let b: i64 = ctx_src;
        let fs: [fn(i64, i64) -> i64; 1] = [ov_first];
        for f in fs {
            let r = f(a, b);
            ctx_res = r;
            break;
        }
        ctx_res
    }
}
