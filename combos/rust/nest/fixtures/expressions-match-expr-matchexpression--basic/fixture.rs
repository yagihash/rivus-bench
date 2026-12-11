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
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn ctx_call_ecallgeneric(ctx_arg: i64) {
    let _a = p("fixture.rs:28:8 ctx_call_ecallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_ecallgeneric_in(ctx_s_in);
}

pub fn flow_arm_first_call_generic() {
    let _a = p("fixture.rs:34:8 flow_arm_first_call_generic");
    let ctx_s = source();
    ctx_call_ecallgeneric(ctx_s);
}

trait CtxRunnerECallIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplECallIfaceIn;

impl CtxRunnerECallIfaceIn for CtxImplECallIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:47:8 CtxImplECallIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn ctx_call_ecalliface(ctx_arg: i64) {
    let _a = p("fixture.rs:63:8 ctx_call_ecalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerECallIfaceIn = &CtxImplECallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_arm_first_call_iface() {
    let _a = p("fixture.rs:70:8 flow_arm_first_call_iface");
    let ctx_s = source();
    ctx_call_ecalliface(ctx_s);
}

pub fn ctx_call_ecallclosure(ctx_arg: i64) {
    let _a = p("fixture.rs:76:8 ctx_call_ecallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:79:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    };
    ctx_cl_in();
}

pub fn flow_arm_first_call_closure() {
    let _a = p("fixture.rs:96:8 flow_arm_first_call_closure");
    let ctx_s = source();
    ctx_call_ecallclosure(ctx_s);
}

pub fn ctx_call_egenericcall_in(ctx_src: i64) {
    let _a = p("fixture.rs:102:8 ctx_call_egenericcall_in");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_arm_first_generic_call() {
    let _a = p("fixture.rs:117:8 flow_arm_first_generic_call");
    let ctx_s = source();
    ctx_gen_egenericcall(ctx_s);
}

pub fn ctx_gen_egenericcall<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:123:8 ctx_gen_egenericcall");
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
        let _a = p("fixture.rs:137:8 CtxImplEGenericIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_arm_first_generic_iface() {
    let _a = p("fixture.rs:153:8 flow_arm_first_generic_iface");
    let ctx_s = source();
    ctx_gen_egenericiface(ctx_s);
}

pub fn ctx_gen_egenericiface<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:159:8 ctx_gen_egenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerEGenericIfaceIn = &CtxImplEGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_arm_first_generic_closure() {
    let _a = p("fixture.rs:167:8 flow_arm_first_generic_closure");
    let ctx_s = source();
    ctx_gen_egenericclosure(ctx_s);
}

pub fn ctx_gen_egenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:173:8 ctx_gen_egenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:177:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    };
    ctx_cl_in();
}

pub fn ctx_call_eifacecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:194:8 ctx_call_eifacecall_in");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

trait CtxRunnerEIfaceCall {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceCall;

impl CtxRunnerEIfaceCall for CtxImplEIfaceCall {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:216:8 CtxImplEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_eifacecall_in(ctx_s_in);
    }
}

pub fn flow_arm_first_iface_call() {
    let _a = p("fixture.rs:223:8 flow_arm_first_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceCall = &CtxImplEIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_eifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:230:8 ctx_gen_eifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

trait CtxRunnerEIfaceGeneric {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceGeneric;

impl CtxRunnerEIfaceGeneric for CtxImplEIfaceGeneric {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:253:8 CtxImplEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_eifacegeneric_in(ctx_s_in);
    }
}

pub fn flow_arm_first_iface_generic() {
    let _a = p("fixture.rs:260:8 flow_arm_first_iface_generic");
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
        let _a = p("fixture.rs:274:8 CtxImplEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:277:25 closure");
            let c: i64 = if d() {
                30
            } else {
                -5
            };
            let x: i64 = match c {
                0.. => ctx_src,
                _ => 20,
            };
            let _u: i64 = 40;
            sink(x);
        };
        ctx_cl_in();
    }
}

pub fn flow_arm_first_iface_closure() {
    let _a = p("fixture.rs:295:8 flow_arm_first_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceClosure = &CtxImplEIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_eclosurecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:302:8 ctx_call_eclosurecall_in");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_arm_first_closure_call() {
    let _a = p("fixture.rs:317:8 flow_arm_first_closure_call");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:320:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_eclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_eclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:328:8 ctx_gen_eclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_arm_first_closure_generic() {
    let _a = p("fixture.rs:344:8 flow_arm_first_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:347:18 closure");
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
        let _a = p("fixture.rs:362:8 CtxImplEClosureIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_arm_first_closure_iface() {
    let _a = p("fixture.rs:378:8 flow_arm_first_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:381:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEClosureIfaceIn = &CtxImplEClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxEFieldClosure {
    f: i64,
}

pub fn flow_arm_first_field_closure() {
    let _a = p("fixture.rs:394:8 flow_arm_first_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxEFieldClosure { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:401:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    };
    ctx_cl_in();
}

struct CtxBoxEClosureFieldIn {
    f: i64,
}

pub fn flow_arm_first_closure_field() {
    let _a = p("fixture.rs:422:8 flow_arm_first_closure_field");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:425:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEClosureFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerEFieldIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplEFieldIfaceIn;

impl CtxRunnerEFieldIfaceIn for CtxImplEFieldIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:453:8 CtxImplEFieldIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

struct CtxBoxEFieldIface {
    f: i64,
}

pub fn flow_arm_first_field_iface() {
    let _a = p("fixture.rs:473:8 flow_arm_first_field_iface");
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
        let _a = p("fixture.rs:495:8 CtxImplEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEIfaceFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_arm_first_iface_field() {
    let _a = p("fixture.rs:515:8 flow_arm_first_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceField = &CtxImplEIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_erefclosure(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:522:8 ctx_store_erefclosure");
    *ctx_p = ctx_v;
}

pub fn flow_arm_first_ref_closure() {
    let _a = p("fixture.rs:527:8 flow_arm_first_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_erefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:534:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    };
    ctx_cl_in();
}

pub fn ctx_store_eclosureref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:551:8 ctx_store_eclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn flow_arm_first_closure_ref() {
    let _a = p("fixture.rs:556:8 flow_arm_first_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:559:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_eclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerERefIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplERefIfaceIn;

impl CtxRunnerERefIfaceIn for CtxImplERefIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:587:8 CtxImplERefIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn ctx_store_erefiface(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:603:8 ctx_store_erefiface");
    *ctx_p = ctx_v;
}

pub fn flow_arm_first_ref_iface() {
    let _a = p("fixture.rs:608:8 flow_arm_first_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_erefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerERefIfaceIn = &CtxImplERefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_eifaceref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:619:8 ctx_store_eifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerEIfaceRef {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceRef;

impl CtxRunnerEIfaceRef for CtxImplEIfaceRef {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:631:8 CtxImplEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_eifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

pub fn flow_arm_first_iface_ref() {
    let _a = p("fixture.rs:651:8 flow_arm_first_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceRef = &CtxImplEIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn flow_arm_first_closure_closure() {
    let _a = p("fixture.rs:658:8 flow_arm_first_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:661:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:664:25 closure");
            let c: i64 = if d() {
                30
            } else {
                -5
            };
            let x: i64 = match c {
                0.. => ctx_src,
                _ => 20,
            };
            let _u: i64 = 40;
            sink(x);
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
        let _a = p("fixture.rs:690:8 CtxImplEIfaceIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => ctx_src,
            _ => 20,
        };
        let _u: i64 = 40;
        sink(x);
    }
}

trait CtxRunnerEIfaceIface {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceIface;

impl CtxRunnerEIfaceIface for CtxImplEIfaceIface {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:713:8 CtxImplEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEIfaceIfaceIn = &CtxImplEIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn flow_arm_first_iface_iface() {
    let _a = p("fixture.rs:721:8 flow_arm_first_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceIface = &CtxImplEIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_egenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:728:8 ctx_gen_egenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => ctx_src,
        _ => 20,
    };
    let _u: i64 = 40;
    sink(x);
}

pub fn flow_arm_first_generic_generic() {
    let _a = p("fixture.rs:744:8 flow_arm_first_generic_generic");
    let ctx_s = source();
    ctx_gen_egenericgeneric(ctx_s);
}

pub fn ctx_gen_egenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:750:8 ctx_gen_egenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_egenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_ccallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:757:8 ctx_gen_ccallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctx_call_ccallgeneric(ctx_arg: i64) {
    let _a = p("fixture.rs:773:8 ctx_call_ccallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_ccallgeneric_in(ctx_s_in);
}

pub fn ctrl_1_call_generic() {
    let _a = p("fixture.rs:779:8 ctrl_1_call_generic");
    let ctx_s = source();
    ctx_call_ccallgeneric(ctx_s);
}

trait CtxRunnerCCallIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCCallIfaceIn;

impl CtxRunnerCCallIfaceIn for CtxImplCCallIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:792:8 CtxImplCCallIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctx_call_ccalliface(ctx_arg: i64) {
    let _a = p("fixture.rs:808:8 ctx_call_ccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCCallIfaceIn = &CtxImplCCallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_1_call_iface() {
    let _a = p("fixture.rs:815:8 ctrl_1_call_iface");
    let ctx_s = source();
    ctx_call_ccalliface(ctx_s);
}

pub fn ctx_call_ccallclosure(ctx_arg: i64) {
    let _a = p("fixture.rs:821:8 ctx_call_ccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:824:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    };
    ctx_cl_in();
}

pub fn ctrl_1_call_closure() {
    let _a = p("fixture.rs:841:8 ctrl_1_call_closure");
    let ctx_s = source();
    ctx_call_ccallclosure(ctx_s);
}

pub fn ctx_call_cgenericcall_in(ctx_src: i64) {
    let _a = p("fixture.rs:847:8 ctx_call_cgenericcall_in");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_generic_call() {
    let _a = p("fixture.rs:862:8 ctrl_1_generic_call");
    let ctx_s = source();
    ctx_gen_cgenericcall(ctx_s);
}

pub fn ctx_gen_cgenericcall<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:868:8 ctx_gen_cgenericcall");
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
        let _a = p("fixture.rs:882:8 CtxImplCGenericIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_generic_iface() {
    let _a = p("fixture.rs:898:8 ctrl_1_generic_iface");
    let ctx_s = source();
    ctx_gen_cgenericiface(ctx_s);
}

pub fn ctx_gen_cgenericiface<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:904:8 ctx_gen_cgenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCGenericIfaceIn = &CtxImplCGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_1_generic_closure() {
    let _a = p("fixture.rs:912:8 ctrl_1_generic_closure");
    let ctx_s = source();
    ctx_gen_cgenericclosure(ctx_s);
}

pub fn ctx_gen_cgenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:918:8 ctx_gen_cgenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:922:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    };
    ctx_cl_in();
}

pub fn ctx_call_cifacecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:939:8 ctx_call_cifacecall_in");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

trait CtxRunnerCIfaceCall {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceCall;

impl CtxRunnerCIfaceCall for CtxImplCIfaceCall {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:961:8 CtxImplCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_cifacecall_in(ctx_s_in);
    }
}

pub fn ctrl_1_iface_call() {
    let _a = p("fixture.rs:968:8 ctrl_1_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceCall = &CtxImplCIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_cifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:975:8 ctx_gen_cifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

trait CtxRunnerCIfaceGeneric {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceGeneric;

impl CtxRunnerCIfaceGeneric for CtxImplCIfaceGeneric {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:998:8 CtxImplCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_cifacegeneric_in(ctx_s_in);
    }
}

pub fn ctrl_1_iface_generic() {
    let _a = p("fixture.rs:1005:8 ctrl_1_iface_generic");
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
        let _a = p("fixture.rs:1019:8 CtxImplCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1022:25 closure");
            let c: i64 = if d() {
                30
            } else {
                -5
            };
            let x: i64 = match c {
                0.. => 10,
                _ => 20,
            };
            let _u: i64 = ctx_src;
            sink(x);
        };
        ctx_cl_in();
    }
}

pub fn ctrl_1_iface_closure() {
    let _a = p("fixture.rs:1040:8 ctrl_1_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceClosure = &CtxImplCIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_cclosurecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:1047:8 ctx_call_cclosurecall_in");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_closure_call() {
    let _a = p("fixture.rs:1062:8 ctrl_1_closure_call");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1065:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_cclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_cclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1073:8 ctx_gen_cclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_closure_generic() {
    let _a = p("fixture.rs:1089:8 ctrl_1_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1092:18 closure");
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
        let _a = p("fixture.rs:1107:8 CtxImplCClosureIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_closure_iface() {
    let _a = p("fixture.rs:1123:8 ctrl_1_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1126:18 closure");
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
    let _a = p("fixture.rs:1139:8 ctrl_1_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxCFieldClosure { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1146:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    };
    ctx_cl_in();
}

struct CtxBoxCClosureFieldIn {
    f: i64,
}

pub fn ctrl_1_closure_field() {
    let _a = p("fixture.rs:1167:8 ctrl_1_closure_field");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1170:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCClosureFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerCFieldIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCFieldIfaceIn;

impl CtxRunnerCFieldIfaceIn for CtxImplCFieldIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1198:8 CtxImplCFieldIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

struct CtxBoxCFieldIface {
    f: i64,
}

pub fn ctrl_1_field_iface() {
    let _a = p("fixture.rs:1218:8 ctrl_1_field_iface");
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
        let _a = p("fixture.rs:1240:8 CtxImplCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCIfaceFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_iface_field() {
    let _a = p("fixture.rs:1260:8 ctrl_1_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceField = &CtxImplCIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_crefclosure(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:1267:8 ctx_store_crefclosure");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref_closure() {
    let _a = p("fixture.rs:1272:8 ctrl_1_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_crefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1279:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    };
    ctx_cl_in();
}

pub fn ctx_store_cclosureref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:1296:8 ctx_store_cclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn ctrl_1_closure_ref() {
    let _a = p("fixture.rs:1301:8 ctrl_1_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1304:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_cclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    };
    ctx_cl();
}

trait CtxRunnerCRefIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCRefIfaceIn;

impl CtxRunnerCRefIfaceIn for CtxImplCRefIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1332:8 CtxImplCRefIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctx_store_crefiface(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:1348:8 ctx_store_crefiface");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref_iface() {
    let _a = p("fixture.rs:1353:8 ctrl_1_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_crefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCRefIfaceIn = &CtxImplCRefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_cifaceref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:1364:8 ctx_store_cifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerCIfaceRef {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceRef;

impl CtxRunnerCIfaceRef for CtxImplCIfaceRef {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1376:8 CtxImplCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_cifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

pub fn ctrl_1_iface_ref() {
    let _a = p("fixture.rs:1396:8 ctrl_1_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceRef = &CtxImplCIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn ctrl_1_closure_closure() {
    let _a = p("fixture.rs:1403:8 ctrl_1_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1406:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1409:25 closure");
            let c: i64 = if d() {
                30
            } else {
                -5
            };
            let x: i64 = match c {
                0.. => 10,
                _ => 20,
            };
            let _u: i64 = ctx_src;
            sink(x);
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
        let _a = p("fixture.rs:1435:8 CtxImplCIfaceIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: i64 = match c {
            0.. => 10,
            _ => 20,
        };
        let _u: i64 = ctx_src;
        sink(x);
    }
}

trait CtxRunnerCIfaceIface {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceIface;

impl CtxRunnerCIfaceIface for CtxImplCIfaceIface {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1458:8 CtxImplCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCIfaceIfaceIn = &CtxImplCIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn ctrl_1_iface_iface() {
    let _a = p("fixture.rs:1466:8 ctrl_1_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceIface = &CtxImplCIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_cgenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1473:8 ctx_gen_cgenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: i64 = match c {
        0.. => 10,
        _ => 20,
    };
    let _u: i64 = ctx_src;
    sink(x);
}

pub fn ctrl_1_generic_generic() {
    let _a = p("fixture.rs:1489:8 ctrl_1_generic_generic");
    let ctx_s = source();
    ctx_gen_cgenericgeneric(ctx_s);
}

pub fn ctx_gen_cgenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1495:8 ctx_gen_cgenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_cgenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_secallgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1502:8 ctx_gen_secallgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn ctx_call_secallgeneric(ctx_arg: String) {
    let _a = p("fixture.rs:1518:8 ctx_call_secallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_secallgeneric_in(ctx_s_in);
}

pub fn flow_arm_first_string_call_generic() {
    let _a = p("fixture.rs:1524:8 flow_arm_first_string_call_generic");
    let ctx_s = source_string();
    ctx_call_secallgeneric(ctx_s);
}

trait CtxRunnerSECallIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSECallIfaceIn;

impl CtxRunnerSECallIfaceIn for CtxImplSECallIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1537:8 CtxImplSECallIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn ctx_call_secalliface(ctx_arg: String) {
    let _a = p("fixture.rs:1553:8 ctx_call_secalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSECallIfaceIn = &CtxImplSECallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_arm_first_string_call_iface() {
    let _a = p("fixture.rs:1560:8 flow_arm_first_string_call_iface");
    let ctx_s = source_string();
    ctx_call_secalliface(ctx_s);
}

pub fn ctx_call_secallclosure(ctx_arg: String) {
    let _a = p("fixture.rs:1566:8 ctx_call_secallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1569:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    };
    ctx_cl_in();
}

pub fn flow_arm_first_string_call_closure() {
    let _a = p("fixture.rs:1586:8 flow_arm_first_string_call_closure");
    let ctx_s = source_string();
    ctx_call_secallclosure(ctx_s);
}

pub fn ctx_call_segenericcall_in(ctx_src: String) {
    let _a = p("fixture.rs:1592:8 ctx_call_segenericcall_in");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_arm_first_string_generic_call() {
    let _a = p("fixture.rs:1607:8 flow_arm_first_string_generic_call");
    let ctx_s = source_string();
    ctx_gen_segenericcall(ctx_s);
}

pub fn ctx_gen_segenericcall<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1613:8 ctx_gen_segenericcall");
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
        let _a = p("fixture.rs:1627:8 CtxImplSEGenericIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_arm_first_string_generic_iface() {
    let _a = p("fixture.rs:1643:8 flow_arm_first_string_generic_iface");
    let ctx_s = source_string();
    ctx_gen_segenericiface(ctx_s);
}

pub fn ctx_gen_segenericiface<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1649:8 ctx_gen_segenericiface");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSEGenericIfaceIn = &CtxImplSEGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_arm_first_string_generic_closure() {
    let _a = p("fixture.rs:1657:8 flow_arm_first_string_generic_closure");
    let ctx_s = source_string();
    ctx_gen_segenericclosure(ctx_s);
}

pub fn ctx_gen_segenericclosure<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1663:8 ctx_gen_segenericclosure");
    let ctx_arg: String = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1667:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    };
    ctx_cl_in();
}

pub fn ctx_call_seifacecall_in(ctx_src: String) {
    let _a = p("fixture.rs:1684:8 ctx_call_seifacecall_in");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

trait CtxRunnerSEIfaceCall {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceCall;

impl CtxRunnerSEIfaceCall for CtxImplSEIfaceCall {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1706:8 CtxImplSEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_seifacecall_in(ctx_s_in);
    }
}

pub fn flow_arm_first_string_iface_call() {
    let _a = p("fixture.rs:1713:8 flow_arm_first_string_iface_call");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceCall = &CtxImplSEIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_seifacegeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1720:8 ctx_gen_seifacegeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

trait CtxRunnerSEIfaceGeneric {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceGeneric;

impl CtxRunnerSEIfaceGeneric for CtxImplSEIfaceGeneric {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1743:8 CtxImplSEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_seifacegeneric_in(ctx_s_in);
    }
}

pub fn flow_arm_first_string_iface_generic() {
    let _a = p("fixture.rs:1750:8 flow_arm_first_string_iface_generic");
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
        let _a = p("fixture.rs:1764:8 CtxImplSEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1767:25 closure");
            let c: i64 = if d() {
                30
            } else {
                -5
            };
            let x: String = match c {
                0.. => ctx_src,
                _ => "c20".to_string(),
            };
            let _u: String = "c40".to_string();
            sink_string(x);
        };
        ctx_cl_in();
    }
}

pub fn flow_arm_first_string_iface_closure() {
    let _a = p("fixture.rs:1785:8 flow_arm_first_string_iface_closure");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceClosure = &CtxImplSEIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_seclosurecall_in(ctx_src: String) {
    let _a = p("fixture.rs:1792:8 ctx_call_seclosurecall_in");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_arm_first_string_closure_call() {
    let _a = p("fixture.rs:1807:8 flow_arm_first_string_closure_call");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1810:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_seclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_seclosuregeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1818:8 ctx_gen_seclosuregeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_arm_first_string_closure_generic() {
    let _a = p("fixture.rs:1834:8 flow_arm_first_string_closure_generic");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1837:18 closure");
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
        let _a = p("fixture.rs:1852:8 CtxImplSEClosureIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_arm_first_string_closure_iface() {
    let _a = p("fixture.rs:1868:8 flow_arm_first_string_closure_iface");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1871:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSEClosureIfaceIn = &CtxImplSEClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxSEFieldClosure {
    f: String,
}

pub fn flow_arm_first_string_field_closure() {
    let _a = p("fixture.rs:1884:8 flow_arm_first_string_field_closure");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSEFieldClosure { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1891:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    };
    ctx_cl_in();
}

struct CtxBoxSEClosureFieldIn {
    f: String,
}

pub fn flow_arm_first_string_closure_field() {
    let _a = p("fixture.rs:1912:8 flow_arm_first_string_closure_field");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1915:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSEClosureFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    };
    ctx_cl();
}

trait CtxRunnerSEFieldIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSEFieldIfaceIn;

impl CtxRunnerSEFieldIfaceIn for CtxImplSEFieldIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1943:8 CtxImplSEFieldIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

struct CtxBoxSEFieldIface {
    f: String,
}

pub fn flow_arm_first_string_field_iface() {
    let _a = p("fixture.rs:1963:8 flow_arm_first_string_field_iface");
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
        let _a = p("fixture.rs:1985:8 CtxImplSEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSEIfaceFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_arm_first_string_iface_field() {
    let _a = p("fixture.rs:2005:8 flow_arm_first_string_iface_field");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceField = &CtxImplSEIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_serefclosure(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:2012:8 ctx_store_serefclosure");
    *ctx_p = ctx_v;
}

pub fn flow_arm_first_string_ref_closure() {
    let _a = p("fixture.rs:2017:8 flow_arm_first_string_ref_closure");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_serefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2024:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    };
    ctx_cl_in();
}

pub fn ctx_store_seclosureref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:2041:8 ctx_store_seclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn flow_arm_first_string_closure_ref() {
    let _a = p("fixture.rs:2046:8 flow_arm_first_string_closure_ref");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2049:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_seclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    };
    ctx_cl();
}

trait CtxRunnerSERefIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSERefIfaceIn;

impl CtxRunnerSERefIfaceIn for CtxImplSERefIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2077:8 CtxImplSERefIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn ctx_store_serefiface(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:2093:8 ctx_store_serefiface");
    *ctx_p = ctx_v;
}

pub fn flow_arm_first_string_ref_iface() {
    let _a = p("fixture.rs:2098:8 flow_arm_first_string_ref_iface");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_serefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSERefIfaceIn = &CtxImplSERefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_seifaceref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:2109:8 ctx_store_seifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerSEIfaceRef {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceRef;

impl CtxRunnerSEIfaceRef for CtxImplSEIfaceRef {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2121:8 CtxImplSEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_seifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

pub fn flow_arm_first_string_iface_ref() {
    let _a = p("fixture.rs:2141:8 flow_arm_first_string_iface_ref");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceRef = &CtxImplSEIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn flow_arm_first_string_closure_closure() {
    let _a = p("fixture.rs:2148:8 flow_arm_first_string_closure_closure");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2151:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:2154:25 closure");
            let c: i64 = if d() {
                30
            } else {
                -5
            };
            let x: String = match c {
                0.. => ctx_src,
                _ => "c20".to_string(),
            };
            let _u: String = "c40".to_string();
            sink_string(x);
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
        let _a = p("fixture.rs:2180:8 CtxImplSEIfaceIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => ctx_src,
            _ => "c20".to_string(),
        };
        let _u: String = "c40".to_string();
        sink_string(x);
    }
}

trait CtxRunnerSEIfaceIface {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceIface;

impl CtxRunnerSEIfaceIface for CtxImplSEIfaceIface {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2203:8 CtxImplSEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSEIfaceIfaceIn = &CtxImplSEIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn flow_arm_first_string_iface_iface() {
    let _a = p("fixture.rs:2211:8 flow_arm_first_string_iface_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceIface = &CtxImplSEIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_segenericgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2218:8 ctx_gen_segenericgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => ctx_src,
        _ => "c20".to_string(),
    };
    let _u: String = "c40".to_string();
    sink_string(x);
}

pub fn flow_arm_first_string_generic_generic() {
    let _a = p("fixture.rs:2234:8 flow_arm_first_string_generic_generic");
    let ctx_s = source_string();
    ctx_gen_segenericgeneric(ctx_s);
}

pub fn ctx_gen_segenericgeneric<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2240:8 ctx_gen_segenericgeneric");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_segenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_sccallgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2247:8 ctx_gen_sccallgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctx_call_sccallgeneric(ctx_arg: String) {
    let _a = p("fixture.rs:2263:8 ctx_call_sccallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_sccallgeneric_in(ctx_s_in);
}

pub fn ctrl_2_call_generic() {
    let _a = p("fixture.rs:2269:8 ctrl_2_call_generic");
    let ctx_s = source_string();
    ctx_call_sccallgeneric(ctx_s);
}

trait CtxRunnerSCCallIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCCallIfaceIn;

impl CtxRunnerSCCallIfaceIn for CtxImplSCCallIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2282:8 CtxImplSCCallIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctx_call_sccalliface(ctx_arg: String) {
    let _a = p("fixture.rs:2298:8 ctx_call_sccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCCallIfaceIn = &CtxImplSCCallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_2_call_iface() {
    let _a = p("fixture.rs:2305:8 ctrl_2_call_iface");
    let ctx_s = source_string();
    ctx_call_sccalliface(ctx_s);
}

pub fn ctx_call_sccallclosure(ctx_arg: String) {
    let _a = p("fixture.rs:2311:8 ctx_call_sccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2314:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    };
    ctx_cl_in();
}

pub fn ctrl_2_call_closure() {
    let _a = p("fixture.rs:2331:8 ctrl_2_call_closure");
    let ctx_s = source_string();
    ctx_call_sccallclosure(ctx_s);
}

pub fn ctx_call_scgenericcall_in(ctx_src: String) {
    let _a = p("fixture.rs:2337:8 ctx_call_scgenericcall_in");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_generic_call() {
    let _a = p("fixture.rs:2352:8 ctrl_2_generic_call");
    let ctx_s = source_string();
    ctx_gen_scgenericcall(ctx_s);
}

pub fn ctx_gen_scgenericcall<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2358:8 ctx_gen_scgenericcall");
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
        let _a = p("fixture.rs:2372:8 CtxImplSCGenericIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_generic_iface() {
    let _a = p("fixture.rs:2388:8 ctrl_2_generic_iface");
    let ctx_s = source_string();
    ctx_gen_scgenericiface(ctx_s);
}

pub fn ctx_gen_scgenericiface<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2394:8 ctx_gen_scgenericiface");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCGenericIfaceIn = &CtxImplSCGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_2_generic_closure() {
    let _a = p("fixture.rs:2402:8 ctrl_2_generic_closure");
    let ctx_s = source_string();
    ctx_gen_scgenericclosure(ctx_s);
}

pub fn ctx_gen_scgenericclosure<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2408:8 ctx_gen_scgenericclosure");
    let ctx_arg: String = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2412:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    };
    ctx_cl_in();
}

pub fn ctx_call_scifacecall_in(ctx_src: String) {
    let _a = p("fixture.rs:2429:8 ctx_call_scifacecall_in");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

trait CtxRunnerSCIfaceCall {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceCall;

impl CtxRunnerSCIfaceCall for CtxImplSCIfaceCall {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2451:8 CtxImplSCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_scifacecall_in(ctx_s_in);
    }
}

pub fn ctrl_2_iface_call() {
    let _a = p("fixture.rs:2458:8 ctrl_2_iface_call");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceCall = &CtxImplSCIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_scifacegeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2465:8 ctx_gen_scifacegeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

trait CtxRunnerSCIfaceGeneric {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceGeneric;

impl CtxRunnerSCIfaceGeneric for CtxImplSCIfaceGeneric {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2488:8 CtxImplSCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_scifacegeneric_in(ctx_s_in);
    }
}

pub fn ctrl_2_iface_generic() {
    let _a = p("fixture.rs:2495:8 ctrl_2_iface_generic");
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
        let _a = p("fixture.rs:2509:8 CtxImplSCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:2512:25 closure");
            let c: i64 = if d() {
                30
            } else {
                -5
            };
            let x: String = match c {
                0.. => "c10".to_string(),
                _ => "c20".to_string(),
            };
            let _u: String = ctx_src;
            sink_string(x);
        };
        ctx_cl_in();
    }
}

pub fn ctrl_2_iface_closure() {
    let _a = p("fixture.rs:2530:8 ctrl_2_iface_closure");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceClosure = &CtxImplSCIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_scclosurecall_in(ctx_src: String) {
    let _a = p("fixture.rs:2537:8 ctx_call_scclosurecall_in");
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_closure_call() {
    let _a = p("fixture.rs:2552:8 ctrl_2_closure_call");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2555:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_scclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_scclosuregeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2563:8 ctx_gen_scclosuregeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_closure_generic() {
    let _a = p("fixture.rs:2579:8 ctrl_2_closure_generic");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2582:18 closure");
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
        let _a = p("fixture.rs:2597:8 CtxImplSCClosureIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_closure_iface() {
    let _a = p("fixture.rs:2613:8 ctrl_2_closure_iface");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2616:18 closure");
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
    let _a = p("fixture.rs:2629:8 ctrl_2_field_closure");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSCFieldClosure { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2636:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    };
    ctx_cl_in();
}

struct CtxBoxSCClosureFieldIn {
    f: String,
}

pub fn ctrl_2_closure_field() {
    let _a = p("fixture.rs:2657:8 ctrl_2_closure_field");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2660:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSCClosureFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    };
    ctx_cl();
}

trait CtxRunnerSCFieldIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCFieldIfaceIn;

impl CtxRunnerSCFieldIfaceIn for CtxImplSCFieldIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2688:8 CtxImplSCFieldIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

struct CtxBoxSCFieldIface {
    f: String,
}

pub fn ctrl_2_field_iface() {
    let _a = p("fixture.rs:2708:8 ctrl_2_field_iface");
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
        let _a = p("fixture.rs:2730:8 CtxImplSCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSCIfaceFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_iface_field() {
    let _a = p("fixture.rs:2750:8 ctrl_2_iface_field");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceField = &CtxImplSCIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_screfclosure(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:2757:8 ctx_store_screfclosure");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref_closure() {
    let _a = p("fixture.rs:2762:8 ctrl_2_ref_closure");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_screfclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2769:21 closure");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    };
    ctx_cl_in();
}

pub fn ctx_store_scclosureref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:2786:8 ctx_store_scclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn ctrl_2_closure_ref() {
    let _a = p("fixture.rs:2791:8 ctrl_2_closure_ref");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2794:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_scclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    };
    ctx_cl();
}

trait CtxRunnerSCRefIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCRefIfaceIn;

impl CtxRunnerSCRefIfaceIn for CtxImplSCRefIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2822:8 CtxImplSCRefIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctx_store_screfiface(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:2838:8 ctx_store_screfiface");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref_iface() {
    let _a = p("fixture.rs:2843:8 ctrl_2_ref_iface");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_screfiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCRefIfaceIn = &CtxImplSCRefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_scifaceref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:2854:8 ctx_store_scifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerSCIfaceRef {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceRef;

impl CtxRunnerSCIfaceRef for CtxImplSCIfaceRef {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2866:8 CtxImplSCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_scifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

pub fn ctrl_2_iface_ref() {
    let _a = p("fixture.rs:2886:8 ctrl_2_iface_ref");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceRef = &CtxImplSCIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn ctrl_2_closure_closure() {
    let _a = p("fixture.rs:2893:8 ctrl_2_closure_closure");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2896:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:2899:25 closure");
            let c: i64 = if d() {
                30
            } else {
                -5
            };
            let x: String = match c {
                0.. => "c10".to_string(),
                _ => "c20".to_string(),
            };
            let _u: String = ctx_src;
            sink_string(x);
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
        let _a = p("fixture.rs:2925:8 CtxImplSCIfaceIfaceIn::run");
        let c: i64 = if d() {
            30
        } else {
            -5
        };
        let x: String = match c {
            0.. => "c10".to_string(),
            _ => "c20".to_string(),
        };
        let _u: String = ctx_src;
        sink_string(x);
    }
}

trait CtxRunnerSCIfaceIface {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceIface;

impl CtxRunnerSCIfaceIface for CtxImplSCIfaceIface {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2948:8 CtxImplSCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSCIfaceIfaceIn = &CtxImplSCIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn ctrl_2_iface_iface() {
    let _a = p("fixture.rs:2956:8 ctrl_2_iface_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceIface = &CtxImplSCIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_scgenericgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2963:8 ctx_gen_scgenericgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let c: i64 = if d() {
        30
    } else {
        -5
    };
    let x: String = match c {
        0.. => "c10".to_string(),
        _ => "c20".to_string(),
    };
    let _u: String = ctx_src;
    sink_string(x);
}

pub fn ctrl_2_generic_generic() {
    let _a = p("fixture.rs:2979:8 ctrl_2_generic_generic");
    let ctx_s = source_string();
    ctx_gen_scgenericgeneric(ctx_s);
}

pub fn ctx_gen_scgenericgeneric<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2985:8 ctx_gen_scgenericgeneric");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_scgenericgeneric_in(ctx_s_in);
}
