use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_gen_ecallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:12:8 ctx_gen_ecallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn ctx_call_ecallgeneric(ctx_arg: i64) {
    let _a = p("fixture.rs:29:8 ctx_call_ecallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_ecallgeneric_in(ctx_s_in);
}

pub fn flow_read_call_generic() {
    let _a = p("fixture.rs:35:8 flow_read_call_generic");
    let ctx_s = source();
    ctx_call_ecallgeneric(ctx_s);
}

trait CtxRunnerECallIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplECallIfaceIn;

impl CtxRunnerECallIfaceIn for CtxImplECallIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:48:8 CtxImplECallIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn ctx_call_ecalliface(ctx_arg: i64) {
    let _a = p("fixture.rs:65:8 ctx_call_ecalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerECallIfaceIn = &CtxImplECallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_read_call_iface() {
    let _a = p("fixture.rs:72:8 flow_read_call_iface");
    let ctx_s = source();
    ctx_call_ecalliface(ctx_s);
}

pub fn ctx_call_ecallclosure(ctx_arg: i64) {
    let _a = p("fixture.rs:78:8 ctx_call_ecallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:81:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    };
    ctx_cl_in();
}

pub fn flow_read_call_closure() {
    let _a = p("fixture.rs:99:8 flow_read_call_closure");
    let ctx_s = source();
    ctx_call_ecallclosure(ctx_s);
}

pub fn ctx_call_egenericcall_in(ctx_src: i64) {
    let _a = p("fixture.rs:105:8 ctx_call_egenericcall_in");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn flow_read_generic_call() {
    let _a = p("fixture.rs:121:8 flow_read_generic_call");
    let ctx_s = source();
    ctx_gen_egenericcall(ctx_s);
}

pub fn ctx_gen_egenericcall<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:127:8 ctx_gen_egenericcall");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_call_egenericcall_in(ctx_s_in);
}

trait CtxRunnerEGenericIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplEGenericIfaceIn;

impl CtxRunnerEGenericIfaceIn for CtxImplEGenericIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:141:8 CtxImplEGenericIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn flow_read_generic_iface() {
    let _a = p("fixture.rs:158:8 flow_read_generic_iface");
    let ctx_s = source();
    ctx_gen_egenericiface(ctx_s);
}

pub fn ctx_gen_egenericiface<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:164:8 ctx_gen_egenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerEGenericIfaceIn = &CtxImplEGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_read_generic_closure() {
    let _a = p("fixture.rs:172:8 flow_read_generic_closure");
    let ctx_s = source();
    ctx_gen_egenericclosure(ctx_s);
}

pub fn ctx_gen_egenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:178:8 ctx_gen_egenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:182:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctx_call_eifacecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:200:8 ctx_call_eifacecall_in");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

trait CtxRunnerEIfaceCall {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceCall;

impl CtxRunnerEIfaceCall for CtxImplEIfaceCall {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:223:8 CtxImplEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_eifacecall_in(ctx_s_in);
    }
}

pub fn flow_read_iface_call() {
    let _a = p("fixture.rs:230:8 flow_read_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceCall = &CtxImplEIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_eifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:237:8 ctx_gen_eifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

trait CtxRunnerEIfaceGeneric {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceGeneric;

impl CtxRunnerEIfaceGeneric for CtxImplEIfaceGeneric {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:261:8 CtxImplEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_eifacegeneric_in(ctx_s_in);
    }
}

pub fn flow_read_iface_generic() {
    let _a = p("fixture.rs:268:8 flow_read_iface_generic");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceGeneric = &CtxImplEIfaceGeneric;
    ctx_r.run(ctx_s);
}

trait CtxRunnerEIfaceClosure {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceClosure;

impl CtxRunnerEIfaceClosure for CtxImplEIfaceClosure {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:282:8 CtxImplEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:285:25 closure");
            struct OvS<T> {
                f: T,
                g: T,
            }
            let a = ctx_src;
            let b = 20;
            let mut s = OvS { f: a, g: b };
            s.g = 30;
            let f = s.f.clone();
            let g = s.g.clone();
            let r = if crate::rt::d() { f } else { g };
            sink(r);
        };
        ctx_cl_in();
    }
}

pub fn flow_read_iface_closure() {
    let _a = p("fixture.rs:304:8 flow_read_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceClosure = &CtxImplEIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_eclosurecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:311:8 ctx_call_eclosurecall_in");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn flow_read_closure_call() {
    let _a = p("fixture.rs:327:8 flow_read_closure_call");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:330:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_eclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_eclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:338:8 ctx_gen_eclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn flow_read_closure_generic() {
    let _a = p("fixture.rs:355:8 flow_read_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:358:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_gen_eclosuregeneric_in(ctx_s_in);
    };
    ctx_cl();
}

trait CtxRunnerEClosureIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplEClosureIfaceIn;

impl CtxRunnerEClosureIfaceIn for CtxImplEClosureIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:373:8 CtxImplEClosureIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn flow_read_closure_iface() {
    let _a = p("fixture.rs:390:8 flow_read_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:393:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEClosureIfaceIn = &CtxImplEClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxEFieldClosure {
    f: i64,
}

pub fn flow_read_field_closure() {
    let _a = p("fixture.rs:406:8 flow_read_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxEFieldClosure { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:413:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    };
    ctx_cl_in();
}

struct CtxBoxEClosureFieldIn {
    f: i64,
}

pub fn flow_read_closure_field() {
    let _a = p("fixture.rs:435:8 flow_read_closure_field");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:438:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEClosureFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerEFieldIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplEFieldIfaceIn;

impl CtxRunnerEFieldIfaceIn for CtxImplEFieldIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:467:8 CtxImplEFieldIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

struct CtxBoxEFieldIface {
    f: i64,
}

pub fn flow_read_field_iface() {
    let _a = p("fixture.rs:488:8 flow_read_field_iface");
    let ctx_s = source();
    let mut ctx_b = CtxBoxEFieldIface { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerEFieldIfaceIn = &CtxImplEFieldIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

struct CtxBoxEIfaceFieldIn {
    f: i64,
}

trait CtxRunnerEIfaceField {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceField;

impl CtxRunnerEIfaceField for CtxImplEIfaceField {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:510:8 CtxImplEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEIfaceFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn flow_read_iface_field() {
    let _a = p("fixture.rs:531:8 flow_read_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceField = &CtxImplEIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_erefclosure(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:538:8 ctx_store_erefclosure");
    *ctx_p = ctx_v;
}

pub fn flow_read_ref_closure() {
    let _a = p("fixture.rs:543:8 flow_read_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_erefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:550:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctx_store_eclosureref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:568:8 ctx_store_eclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn flow_read_closure_ref() {
    let _a = p("fixture.rs:573:8 flow_read_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:576:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_eclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerERefIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplERefIfaceIn;

impl CtxRunnerERefIfaceIn for CtxImplERefIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:605:8 CtxImplERefIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn ctx_store_erefiface(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:622:8 ctx_store_erefiface");
    *ctx_p = ctx_v;
}

pub fn flow_read_ref_iface() {
    let _a = p("fixture.rs:627:8 flow_read_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_erefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerERefIfaceIn = &CtxImplERefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_eifaceref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:638:8 ctx_store_eifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerEIfaceRef {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceRef;

impl CtxRunnerEIfaceRef for CtxImplEIfaceRef {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:650:8 CtxImplEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_eifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn flow_read_iface_ref() {
    let _a = p("fixture.rs:671:8 flow_read_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceRef = &CtxImplEIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn flow_read_closure_closure() {
    let _a = p("fixture.rs:678:8 flow_read_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:681:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:684:25 closure");
            struct OvS<T> {
                f: T,
                g: T,
            }
            let a = ctx_src;
            let b = 20;
            let mut s = OvS { f: a, g: b };
            s.g = 30;
            let f = s.f.clone();
            let g = s.g.clone();
            let r = if crate::rt::d() { f } else { g };
            sink(r);
        };
        ctx_cl_in();
    };
    ctx_cl();
}

trait CtxRunnerEIfaceIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplEIfaceIfaceIn;

impl CtxRunnerEIfaceIfaceIn for CtxImplEIfaceIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:711:8 CtxImplEIfaceIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = 20;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

trait CtxRunnerEIfaceIface {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceIface;

impl CtxRunnerEIfaceIface for CtxImplEIfaceIface {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:735:8 CtxImplEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEIfaceIfaceIn = &CtxImplEIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn flow_read_iface_iface() {
    let _a = p("fixture.rs:743:8 flow_read_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceIface = &CtxImplEIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_egenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:750:8 ctx_gen_egenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = 20;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn flow_read_generic_generic() {
    let _a = p("fixture.rs:767:8 flow_read_generic_generic");
    let ctx_s = source();
    ctx_gen_egenericgeneric(ctx_s);
}

pub fn ctx_gen_egenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:773:8 ctx_gen_egenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_egenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_ccallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:780:8 ctx_gen_ccallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = 10;
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn ctx_call_ccallgeneric(ctx_arg: i64) {
    let _a = p("fixture.rs:797:8 ctx_call_ccallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_ccallgeneric_in(ctx_s_in);
}

pub fn ctrl_1_call_generic() {
    let _a = p("fixture.rs:803:8 ctrl_1_call_generic");
    let ctx_s = source();
    ctx_call_ccallgeneric(ctx_s);
}

trait CtxRunnerCCallIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCCallIfaceIn;

impl CtxRunnerCCallIfaceIn for CtxImplCCallIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:816:8 CtxImplCCallIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn ctx_call_ccalliface(ctx_arg: i64) {
    let _a = p("fixture.rs:833:8 ctx_call_ccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCCallIfaceIn = &CtxImplCCallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_1_call_iface() {
    let _a = p("fixture.rs:840:8 ctrl_1_call_iface");
    let ctx_s = source();
    ctx_call_ccalliface(ctx_s);
}

pub fn ctx_call_ccallclosure(ctx_arg: i64) {
    let _a = p("fixture.rs:846:8 ctx_call_ccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:849:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctrl_1_call_closure() {
    let _a = p("fixture.rs:867:8 ctrl_1_call_closure");
    let ctx_s = source();
    ctx_call_ccallclosure(ctx_s);
}

pub fn ctx_call_cgenericcall_in(ctx_src: i64) {
    let _a = p("fixture.rs:873:8 ctx_call_cgenericcall_in");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = 10;
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn ctrl_1_generic_call() {
    let _a = p("fixture.rs:889:8 ctrl_1_generic_call");
    let ctx_s = source();
    ctx_gen_cgenericcall(ctx_s);
}

pub fn ctx_gen_cgenericcall<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:895:8 ctx_gen_cgenericcall");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_call_cgenericcall_in(ctx_s_in);
}

trait CtxRunnerCGenericIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCGenericIfaceIn;

impl CtxRunnerCGenericIfaceIn for CtxImplCGenericIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:909:8 CtxImplCGenericIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn ctrl_1_generic_iface() {
    let _a = p("fixture.rs:926:8 ctrl_1_generic_iface");
    let ctx_s = source();
    ctx_gen_cgenericiface(ctx_s);
}

pub fn ctx_gen_cgenericiface<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:932:8 ctx_gen_cgenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCGenericIfaceIn = &CtxImplCGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_1_generic_closure() {
    let _a = p("fixture.rs:940:8 ctrl_1_generic_closure");
    let ctx_s = source();
    ctx_gen_cgenericclosure(ctx_s);
}

pub fn ctx_gen_cgenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:946:8 ctx_gen_cgenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:950:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctx_call_cifacecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:968:8 ctx_call_cifacecall_in");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = 10;
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

trait CtxRunnerCIfaceCall {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceCall;

impl CtxRunnerCIfaceCall for CtxImplCIfaceCall {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:991:8 CtxImplCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_cifacecall_in(ctx_s_in);
    }
}

pub fn ctrl_1_iface_call() {
    let _a = p("fixture.rs:998:8 ctrl_1_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceCall = &CtxImplCIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_cifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1005:8 ctx_gen_cifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = 10;
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

trait CtxRunnerCIfaceGeneric {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceGeneric;

impl CtxRunnerCIfaceGeneric for CtxImplCIfaceGeneric {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1029:8 CtxImplCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_cifacegeneric_in(ctx_s_in);
    }
}

pub fn ctrl_1_iface_generic() {
    let _a = p("fixture.rs:1036:8 ctrl_1_iface_generic");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceGeneric = &CtxImplCIfaceGeneric;
    ctx_r.run(ctx_s);
}

trait CtxRunnerCIfaceClosure {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceClosure;

impl CtxRunnerCIfaceClosure for CtxImplCIfaceClosure {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1050:8 CtxImplCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1053:25 closure");
            struct OvS<T> {
                f: T,
                g: T,
            }
            let a = 10;
            let b = ctx_src;
            let mut s = OvS { f: a, g: b };
            s.g = 30;
            let f = s.f.clone();
            let g = s.g.clone();
            let r = if crate::rt::d() { f } else { g };
            sink(r);
        };
        ctx_cl_in();
    }
}

pub fn ctrl_1_iface_closure() {
    let _a = p("fixture.rs:1072:8 ctrl_1_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceClosure = &CtxImplCIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_cclosurecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:1079:8 ctx_call_cclosurecall_in");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = 10;
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn ctrl_1_closure_call() {
    let _a = p("fixture.rs:1095:8 ctrl_1_closure_call");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1098:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_cclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_cclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1106:8 ctx_gen_cclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = 10;
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn ctrl_1_closure_generic() {
    let _a = p("fixture.rs:1123:8 ctrl_1_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1126:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_gen_cclosuregeneric_in(ctx_s_in);
    };
    ctx_cl();
}

trait CtxRunnerCClosureIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCClosureIfaceIn;

impl CtxRunnerCClosureIfaceIn for CtxImplCClosureIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1141:8 CtxImplCClosureIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn ctrl_1_closure_iface() {
    let _a = p("fixture.rs:1158:8 ctrl_1_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1161:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCClosureIfaceIn = &CtxImplCClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxCFieldClosure {
    f: i64,
}

pub fn ctrl_1_field_closure() {
    let _a = p("fixture.rs:1174:8 ctrl_1_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxCFieldClosure { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1181:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    };
    ctx_cl_in();
}

struct CtxBoxCClosureFieldIn {
    f: i64,
}

pub fn ctrl_1_closure_field() {
    let _a = p("fixture.rs:1203:8 ctrl_1_closure_field");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1206:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCClosureFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerCFieldIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCFieldIfaceIn;

impl CtxRunnerCFieldIfaceIn for CtxImplCFieldIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1235:8 CtxImplCFieldIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

struct CtxBoxCFieldIface {
    f: i64,
}

pub fn ctrl_1_field_iface() {
    let _a = p("fixture.rs:1256:8 ctrl_1_field_iface");
    let ctx_s = source();
    let mut ctx_b = CtxBoxCFieldIface { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCFieldIfaceIn = &CtxImplCFieldIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

struct CtxBoxCIfaceFieldIn {
    f: i64,
}

trait CtxRunnerCIfaceField {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceField;

impl CtxRunnerCIfaceField for CtxImplCIfaceField {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1278:8 CtxImplCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCIfaceFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn ctrl_1_iface_field() {
    let _a = p("fixture.rs:1299:8 ctrl_1_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceField = &CtxImplCIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_crefclosure(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:1306:8 ctx_store_crefclosure");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref_closure() {
    let _a = p("fixture.rs:1311:8 ctrl_1_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_crefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1318:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctx_store_cclosureref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:1336:8 ctx_store_cclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn ctrl_1_closure_ref() {
    let _a = p("fixture.rs:1341:8 ctrl_1_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1344:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_cclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerCRefIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCRefIfaceIn;

impl CtxRunnerCRefIfaceIn for CtxImplCRefIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1373:8 CtxImplCRefIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn ctx_store_crefiface(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:1390:8 ctx_store_crefiface");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref_iface() {
    let _a = p("fixture.rs:1395:8 ctrl_1_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_crefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCRefIfaceIn = &CtxImplCRefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_cifaceref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:1406:8 ctx_store_cifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerCIfaceRef {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceRef;

impl CtxRunnerCIfaceRef for CtxImplCIfaceRef {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1418:8 CtxImplCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_cifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

pub fn ctrl_1_iface_ref() {
    let _a = p("fixture.rs:1439:8 ctrl_1_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceRef = &CtxImplCIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn ctrl_1_closure_closure() {
    let _a = p("fixture.rs:1446:8 ctrl_1_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1449:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1452:25 closure");
            struct OvS<T> {
                f: T,
                g: T,
            }
            let a = 10;
            let b = ctx_src;
            let mut s = OvS { f: a, g: b };
            s.g = 30;
            let f = s.f.clone();
            let g = s.g.clone();
            let r = if crate::rt::d() { f } else { g };
            sink(r);
        };
        ctx_cl_in();
    };
    ctx_cl();
}

trait CtxRunnerCIfaceIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCIfaceIfaceIn;

impl CtxRunnerCIfaceIfaceIn for CtxImplCIfaceIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1479:8 CtxImplCIfaceIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = 10;
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = 30;
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink(r);
    }
}

trait CtxRunnerCIfaceIface {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceIface;

impl CtxRunnerCIfaceIface for CtxImplCIfaceIface {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1503:8 CtxImplCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCIfaceIfaceIn = &CtxImplCIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn ctrl_1_iface_iface() {
    let _a = p("fixture.rs:1511:8 ctrl_1_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceIface = &CtxImplCIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_cgenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1518:8 ctx_gen_cgenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = 10;
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = 30;
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink(r);
}

pub fn ctrl_1_generic_generic() {
    let _a = p("fixture.rs:1535:8 ctrl_1_generic_generic");
    let ctx_s = source();
    ctx_gen_cgenericgeneric(ctx_s);
}

pub fn ctx_gen_cgenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1541:8 ctx_gen_cgenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_cgenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_secallgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1548:8 ctx_gen_secallgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = "c20".to_string();
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn ctx_call_secallgeneric(ctx_arg: String) {
    let _a = p("fixture.rs:1565:8 ctx_call_secallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_secallgeneric_in(ctx_s_in);
}

pub fn flow_read_string_call_generic() {
    let _a = p("fixture.rs:1571:8 flow_read_string_call_generic");
    let ctx_s = source_string();
    ctx_call_secallgeneric(ctx_s);
}

trait CtxRunnerSECallIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSECallIfaceIn;

impl CtxRunnerSECallIfaceIn for CtxImplSECallIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1584:8 CtxImplSECallIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn ctx_call_secalliface(ctx_arg: String) {
    let _a = p("fixture.rs:1601:8 ctx_call_secalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSECallIfaceIn = &CtxImplSECallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_read_string_call_iface() {
    let _a = p("fixture.rs:1608:8 flow_read_string_call_iface");
    let ctx_s = source_string();
    ctx_call_secalliface(ctx_s);
}

pub fn ctx_call_secallclosure(ctx_arg: String) {
    let _a = p("fixture.rs:1614:8 ctx_call_secallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1617:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    };
    ctx_cl_in();
}

pub fn flow_read_string_call_closure() {
    let _a = p("fixture.rs:1635:8 flow_read_string_call_closure");
    let ctx_s = source_string();
    ctx_call_secallclosure(ctx_s);
}

pub fn ctx_call_segenericcall_in(ctx_src: String) {
    let _a = p("fixture.rs:1641:8 ctx_call_segenericcall_in");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = "c20".to_string();
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn flow_read_string_generic_call() {
    let _a = p("fixture.rs:1657:8 flow_read_string_generic_call");
    let ctx_s = source_string();
    ctx_gen_segenericcall(ctx_s);
}

pub fn ctx_gen_segenericcall<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1663:8 ctx_gen_segenericcall");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_call_segenericcall_in(ctx_s_in);
}

trait CtxRunnerSEGenericIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSEGenericIfaceIn;

impl CtxRunnerSEGenericIfaceIn for CtxImplSEGenericIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1677:8 CtxImplSEGenericIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn flow_read_string_generic_iface() {
    let _a = p("fixture.rs:1694:8 flow_read_string_generic_iface");
    let ctx_s = source_string();
    ctx_gen_segenericiface(ctx_s);
}

pub fn ctx_gen_segenericiface<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1700:8 ctx_gen_segenericiface");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSEGenericIfaceIn = &CtxImplSEGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_read_string_generic_closure() {
    let _a = p("fixture.rs:1708:8 flow_read_string_generic_closure");
    let ctx_s = source_string();
    ctx_gen_segenericclosure(ctx_s);
}

pub fn ctx_gen_segenericclosure<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1714:8 ctx_gen_segenericclosure");
    let ctx_arg: String = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1718:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    };
    ctx_cl_in();
}

pub fn ctx_call_seifacecall_in(ctx_src: String) {
    let _a = p("fixture.rs:1736:8 ctx_call_seifacecall_in");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = "c20".to_string();
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

trait CtxRunnerSEIfaceCall {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceCall;

impl CtxRunnerSEIfaceCall for CtxImplSEIfaceCall {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1759:8 CtxImplSEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_seifacecall_in(ctx_s_in);
    }
}

pub fn flow_read_string_iface_call() {
    let _a = p("fixture.rs:1766:8 flow_read_string_iface_call");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceCall = &CtxImplSEIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_seifacegeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1773:8 ctx_gen_seifacegeneric_in");
    let ctx_src: String = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = "c20".to_string();
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

trait CtxRunnerSEIfaceGeneric {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceGeneric;

impl CtxRunnerSEIfaceGeneric for CtxImplSEIfaceGeneric {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1797:8 CtxImplSEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_seifacegeneric_in(ctx_s_in);
    }
}

pub fn flow_read_string_iface_generic() {
    let _a = p("fixture.rs:1804:8 flow_read_string_iface_generic");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceGeneric = &CtxImplSEIfaceGeneric;
    ctx_r.run(ctx_s);
}

trait CtxRunnerSEIfaceClosure {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceClosure;

impl CtxRunnerSEIfaceClosure for CtxImplSEIfaceClosure {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1818:8 CtxImplSEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1821:25 closure");
            struct OvS<T> {
                f: T,
                g: T,
            }
            let a = ctx_src;
            let b = "c20".to_string();
            let mut s = OvS { f: a, g: b };
            s.g = "c30".to_string();
            let f = s.f.clone();
            let g = s.g.clone();
            let r = if crate::rt::d() { f } else { g };
            sink_string(r);
        };
        ctx_cl_in();
    }
}

pub fn flow_read_string_iface_closure() {
    let _a = p("fixture.rs:1840:8 flow_read_string_iface_closure");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceClosure = &CtxImplSEIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_seclosurecall_in(ctx_src: String) {
    let _a = p("fixture.rs:1847:8 ctx_call_seclosurecall_in");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = "c20".to_string();
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn flow_read_string_closure_call() {
    let _a = p("fixture.rs:1863:8 flow_read_string_closure_call");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1866:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_seclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_seclosuregeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1874:8 ctx_gen_seclosuregeneric_in");
    let ctx_src: String = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = "c20".to_string();
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn flow_read_string_closure_generic() {
    let _a = p("fixture.rs:1891:8 flow_read_string_closure_generic");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1894:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_gen_seclosuregeneric_in(ctx_s_in);
    };
    ctx_cl();
}

trait CtxRunnerSEClosureIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSEClosureIfaceIn;

impl CtxRunnerSEClosureIfaceIn for CtxImplSEClosureIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1909:8 CtxImplSEClosureIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn flow_read_string_closure_iface() {
    let _a = p("fixture.rs:1926:8 flow_read_string_closure_iface");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1929:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSEClosureIfaceIn = &CtxImplSEClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxSEFieldClosure {
    f: String,
}

pub fn flow_read_string_field_closure() {
    let _a = p("fixture.rs:1942:8 flow_read_string_field_closure");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSEFieldClosure { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1949:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    };
    ctx_cl_in();
}

struct CtxBoxSEClosureFieldIn {
    f: String,
}

pub fn flow_read_string_closure_field() {
    let _a = p("fixture.rs:1971:8 flow_read_string_closure_field");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1974:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSEClosureFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSEFieldIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSEFieldIfaceIn;

impl CtxRunnerSEFieldIfaceIn for CtxImplSEFieldIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2003:8 CtxImplSEFieldIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

struct CtxBoxSEFieldIface {
    f: String,
}

pub fn flow_read_string_field_iface() {
    let _a = p("fixture.rs:2024:8 flow_read_string_field_iface");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSEFieldIface { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSEFieldIfaceIn = &CtxImplSEFieldIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

struct CtxBoxSEIfaceFieldIn {
    f: String,
}

trait CtxRunnerSEIfaceField {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceField;

impl CtxRunnerSEIfaceField for CtxImplSEIfaceField {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2046:8 CtxImplSEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSEIfaceFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn flow_read_string_iface_field() {
    let _a = p("fixture.rs:2067:8 flow_read_string_iface_field");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceField = &CtxImplSEIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_serefclosure(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:2074:8 ctx_store_serefclosure");
    *ctx_p = ctx_v;
}

pub fn flow_read_string_ref_closure() {
    let _a = p("fixture.rs:2079:8 flow_read_string_ref_closure");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_serefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2086:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    };
    ctx_cl_in();
}

pub fn ctx_store_seclosureref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:2104:8 ctx_store_seclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn flow_read_string_closure_ref() {
    let _a = p("fixture.rs:2109:8 flow_read_string_closure_ref");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2112:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_seclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSERefIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSERefIfaceIn;

impl CtxRunnerSERefIfaceIn for CtxImplSERefIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2141:8 CtxImplSERefIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn ctx_store_serefiface(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:2158:8 ctx_store_serefiface");
    *ctx_p = ctx_v;
}

pub fn flow_read_string_ref_iface() {
    let _a = p("fixture.rs:2163:8 flow_read_string_ref_iface");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_serefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSERefIfaceIn = &CtxImplSERefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_seifaceref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:2174:8 ctx_store_seifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerSEIfaceRef {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceRef;

impl CtxRunnerSEIfaceRef for CtxImplSEIfaceRef {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2186:8 CtxImplSEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_seifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn flow_read_string_iface_ref() {
    let _a = p("fixture.rs:2207:8 flow_read_string_iface_ref");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceRef = &CtxImplSEIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn flow_read_string_closure_closure() {
    let _a = p("fixture.rs:2214:8 flow_read_string_closure_closure");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2217:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:2220:25 closure");
            struct OvS<T> {
                f: T,
                g: T,
            }
            let a = ctx_src;
            let b = "c20".to_string();
            let mut s = OvS { f: a, g: b };
            s.g = "c30".to_string();
            let f = s.f.clone();
            let g = s.g.clone();
            let r = if crate::rt::d() { f } else { g };
            sink_string(r);
        };
        ctx_cl_in();
    };
    ctx_cl();
}

trait CtxRunnerSEIfaceIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSEIfaceIfaceIn;

impl CtxRunnerSEIfaceIfaceIn for CtxImplSEIfaceIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2247:8 CtxImplSEIfaceIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = ctx_src;
        let b = "c20".to_string();
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

trait CtxRunnerSEIfaceIface {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceIface;

impl CtxRunnerSEIfaceIface for CtxImplSEIfaceIface {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2271:8 CtxImplSEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSEIfaceIfaceIn = &CtxImplSEIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn flow_read_string_iface_iface() {
    let _a = p("fixture.rs:2279:8 flow_read_string_iface_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceIface = &CtxImplSEIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_segenericgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2286:8 ctx_gen_segenericgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = ctx_src;
    let b = "c20".to_string();
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn flow_read_string_generic_generic() {
    let _a = p("fixture.rs:2303:8 flow_read_string_generic_generic");
    let ctx_s = source_string();
    ctx_gen_segenericgeneric(ctx_s);
}

pub fn ctx_gen_segenericgeneric<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2309:8 ctx_gen_segenericgeneric");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_segenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_sccallgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2316:8 ctx_gen_sccallgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = "c10".to_string();
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn ctx_call_sccallgeneric(ctx_arg: String) {
    let _a = p("fixture.rs:2333:8 ctx_call_sccallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_sccallgeneric_in(ctx_s_in);
}

pub fn ctrl_2_call_generic() {
    let _a = p("fixture.rs:2339:8 ctrl_2_call_generic");
    let ctx_s = source_string();
    ctx_call_sccallgeneric(ctx_s);
}

trait CtxRunnerSCCallIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCCallIfaceIn;

impl CtxRunnerSCCallIfaceIn for CtxImplSCCallIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2352:8 CtxImplSCCallIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn ctx_call_sccalliface(ctx_arg: String) {
    let _a = p("fixture.rs:2369:8 ctx_call_sccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCCallIfaceIn = &CtxImplSCCallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_2_call_iface() {
    let _a = p("fixture.rs:2376:8 ctrl_2_call_iface");
    let ctx_s = source_string();
    ctx_call_sccalliface(ctx_s);
}

pub fn ctx_call_sccallclosure(ctx_arg: String) {
    let _a = p("fixture.rs:2382:8 ctx_call_sccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2385:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    };
    ctx_cl_in();
}

pub fn ctrl_2_call_closure() {
    let _a = p("fixture.rs:2403:8 ctrl_2_call_closure");
    let ctx_s = source_string();
    ctx_call_sccallclosure(ctx_s);
}

pub fn ctx_call_scgenericcall_in(ctx_src: String) {
    let _a = p("fixture.rs:2409:8 ctx_call_scgenericcall_in");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = "c10".to_string();
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn ctrl_2_generic_call() {
    let _a = p("fixture.rs:2425:8 ctrl_2_generic_call");
    let ctx_s = source_string();
    ctx_gen_scgenericcall(ctx_s);
}

pub fn ctx_gen_scgenericcall<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2431:8 ctx_gen_scgenericcall");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_call_scgenericcall_in(ctx_s_in);
}

trait CtxRunnerSCGenericIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCGenericIfaceIn;

impl CtxRunnerSCGenericIfaceIn for CtxImplSCGenericIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2445:8 CtxImplSCGenericIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn ctrl_2_generic_iface() {
    let _a = p("fixture.rs:2462:8 ctrl_2_generic_iface");
    let ctx_s = source_string();
    ctx_gen_scgenericiface(ctx_s);
}

pub fn ctx_gen_scgenericiface<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2468:8 ctx_gen_scgenericiface");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCGenericIfaceIn = &CtxImplSCGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_2_generic_closure() {
    let _a = p("fixture.rs:2476:8 ctrl_2_generic_closure");
    let ctx_s = source_string();
    ctx_gen_scgenericclosure(ctx_s);
}

pub fn ctx_gen_scgenericclosure<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2482:8 ctx_gen_scgenericclosure");
    let ctx_arg: String = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2486:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    };
    ctx_cl_in();
}

pub fn ctx_call_scifacecall_in(ctx_src: String) {
    let _a = p("fixture.rs:2504:8 ctx_call_scifacecall_in");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = "c10".to_string();
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

trait CtxRunnerSCIfaceCall {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceCall;

impl CtxRunnerSCIfaceCall for CtxImplSCIfaceCall {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2527:8 CtxImplSCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_scifacecall_in(ctx_s_in);
    }
}

pub fn ctrl_2_iface_call() {
    let _a = p("fixture.rs:2534:8 ctrl_2_iface_call");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceCall = &CtxImplSCIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_scifacegeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2541:8 ctx_gen_scifacegeneric_in");
    let ctx_src: String = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = "c10".to_string();
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

trait CtxRunnerSCIfaceGeneric {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceGeneric;

impl CtxRunnerSCIfaceGeneric for CtxImplSCIfaceGeneric {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2565:8 CtxImplSCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_scifacegeneric_in(ctx_s_in);
    }
}

pub fn ctrl_2_iface_generic() {
    let _a = p("fixture.rs:2572:8 ctrl_2_iface_generic");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceGeneric = &CtxImplSCIfaceGeneric;
    ctx_r.run(ctx_s);
}

trait CtxRunnerSCIfaceClosure {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceClosure;

impl CtxRunnerSCIfaceClosure for CtxImplSCIfaceClosure {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2586:8 CtxImplSCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:2589:25 closure");
            struct OvS<T> {
                f: T,
                g: T,
            }
            let a = "c10".to_string();
            let b = ctx_src;
            let mut s = OvS { f: a, g: b };
            s.g = "c30".to_string();
            let f = s.f.clone();
            let g = s.g.clone();
            let r = if crate::rt::d() { f } else { g };
            sink_string(r);
        };
        ctx_cl_in();
    }
}

pub fn ctrl_2_iface_closure() {
    let _a = p("fixture.rs:2608:8 ctrl_2_iface_closure");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceClosure = &CtxImplSCIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_scclosurecall_in(ctx_src: String) {
    let _a = p("fixture.rs:2615:8 ctx_call_scclosurecall_in");
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = "c10".to_string();
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn ctrl_2_closure_call() {
    let _a = p("fixture.rs:2631:8 ctrl_2_closure_call");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2634:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_scclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_scclosuregeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2642:8 ctx_gen_scclosuregeneric_in");
    let ctx_src: String = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = "c10".to_string();
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn ctrl_2_closure_generic() {
    let _a = p("fixture.rs:2659:8 ctrl_2_closure_generic");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2662:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_gen_scclosuregeneric_in(ctx_s_in);
    };
    ctx_cl();
}

trait CtxRunnerSCClosureIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCClosureIfaceIn;

impl CtxRunnerSCClosureIfaceIn for CtxImplSCClosureIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2677:8 CtxImplSCClosureIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn ctrl_2_closure_iface() {
    let _a = p("fixture.rs:2694:8 ctrl_2_closure_iface");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2697:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSCClosureIfaceIn = &CtxImplSCClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxSCFieldClosure {
    f: String,
}

pub fn ctrl_2_field_closure() {
    let _a = p("fixture.rs:2710:8 ctrl_2_field_closure");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSCFieldClosure { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2717:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    };
    ctx_cl_in();
}

struct CtxBoxSCClosureFieldIn {
    f: String,
}

pub fn ctrl_2_closure_field() {
    let _a = p("fixture.rs:2739:8 ctrl_2_closure_field");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2742:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSCClosureFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSCFieldIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCFieldIfaceIn;

impl CtxRunnerSCFieldIfaceIn for CtxImplSCFieldIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2771:8 CtxImplSCFieldIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

struct CtxBoxSCFieldIface {
    f: String,
}

pub fn ctrl_2_field_iface() {
    let _a = p("fixture.rs:2792:8 ctrl_2_field_iface");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSCFieldIface { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCFieldIfaceIn = &CtxImplSCFieldIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

struct CtxBoxSCIfaceFieldIn {
    f: String,
}

trait CtxRunnerSCIfaceField {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceField;

impl CtxRunnerSCIfaceField for CtxImplSCIfaceField {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2814:8 CtxImplSCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSCIfaceFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn ctrl_2_iface_field() {
    let _a = p("fixture.rs:2835:8 ctrl_2_iface_field");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceField = &CtxImplSCIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_screfclosure(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:2842:8 ctx_store_screfclosure");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref_closure() {
    let _a = p("fixture.rs:2847:8 ctrl_2_ref_closure");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_screfclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2854:21 closure");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    };
    ctx_cl_in();
}

pub fn ctx_store_scclosureref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:2872:8 ctx_store_scclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn ctrl_2_closure_ref() {
    let _a = p("fixture.rs:2877:8 ctrl_2_closure_ref");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2880:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_scclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSCRefIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCRefIfaceIn;

impl CtxRunnerSCRefIfaceIn for CtxImplSCRefIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2909:8 CtxImplSCRefIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn ctx_store_screfiface(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:2926:8 ctx_store_screfiface");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref_iface() {
    let _a = p("fixture.rs:2931:8 ctrl_2_ref_iface");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_screfiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCRefIfaceIn = &CtxImplSCRefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_scifaceref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:2942:8 ctx_store_scifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerSCIfaceRef {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceRef;

impl CtxRunnerSCIfaceRef for CtxImplSCIfaceRef {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2954:8 CtxImplSCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_scifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

pub fn ctrl_2_iface_ref() {
    let _a = p("fixture.rs:2975:8 ctrl_2_iface_ref");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceRef = &CtxImplSCIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn ctrl_2_closure_closure() {
    let _a = p("fixture.rs:2982:8 ctrl_2_closure_closure");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2985:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:2988:25 closure");
            struct OvS<T> {
                f: T,
                g: T,
            }
            let a = "c10".to_string();
            let b = ctx_src;
            let mut s = OvS { f: a, g: b };
            s.g = "c30".to_string();
            let f = s.f.clone();
            let g = s.g.clone();
            let r = if crate::rt::d() { f } else { g };
            sink_string(r);
        };
        ctx_cl_in();
    };
    ctx_cl();
}

trait CtxRunnerSCIfaceIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCIfaceIfaceIn;

impl CtxRunnerSCIfaceIfaceIn for CtxImplSCIfaceIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:3015:8 CtxImplSCIfaceIfaceIn::run");
        struct OvS<T> {
            f: T,
            g: T,
        }
        let a = "c10".to_string();
        let b = ctx_src;
        let mut s = OvS { f: a, g: b };
        s.g = "c30".to_string();
        let f = s.f.clone();
        let g = s.g.clone();
        let r = if crate::rt::d() { f } else { g };
        sink_string(r);
    }
}

trait CtxRunnerSCIfaceIface {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceIface;

impl CtxRunnerSCIfaceIface for CtxImplSCIfaceIface {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:3039:8 CtxImplSCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSCIfaceIfaceIn = &CtxImplSCIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn ctrl_2_iface_iface() {
    let _a = p("fixture.rs:3047:8 ctrl_2_iface_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceIface = &CtxImplSCIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_scgenericgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:3054:8 ctx_gen_scgenericgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    struct OvS<T> {
        f: T,
        g: T,
    }
    let a = "c10".to_string();
    let b = ctx_src;
    let mut s = OvS { f: a, g: b };
    s.g = "c30".to_string();
    let f = s.f.clone();
    let g = s.g.clone();
    let r = if crate::rt::d() { f } else { g };
    sink_string(r);
}

pub fn ctrl_2_generic_generic() {
    let _a = p("fixture.rs:3071:8 ctrl_2_generic_generic");
    let ctx_s = source_string();
    ctx_gen_scgenericgeneric(ctx_s);
}

pub fn ctx_gen_scgenericgeneric<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:3077:8 ctx_gen_scgenericgeneric");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_scgenericgeneric_in(ctx_s_in);
}
