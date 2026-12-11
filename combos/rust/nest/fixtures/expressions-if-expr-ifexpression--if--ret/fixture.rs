use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_gen_ecallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_gen_ecallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    x
}

pub fn ctx_call_ecallgeneric(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:24:8 ctx_call_ecallgeneric");
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_ecallgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn flow_if_then_call_generic() {
    let _a = p("fixture.rs:31:8 flow_if_then_call_generic");
    let ctx_s = source();
    let ctx_r = ctx_call_ecallgeneric(ctx_s);
    sink(ctx_r);
}

trait CtxRunnerECallIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplECallIfaceIn;

impl CtxRunnerECallIfaceIn for CtxImplECallIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:45:8 CtxImplECallIfaceIn::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        x
    }
}

pub fn ctx_call_ecalliface(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:57:8 ctx_call_ecalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerECallIfaceIn = &CtxImplECallIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn flow_if_then_call_iface() {
    let _a = p("fixture.rs:65:8 flow_if_then_call_iface");
    let ctx_s = source();
    let ctx_r = ctx_call_ecalliface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_ecallclosure(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:72:8 ctx_call_ecallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:75:21 closure");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        x
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn flow_if_then_call_closure() {
    let _a = p("fixture.rs:89:8 flow_if_then_call_closure");
    let ctx_s = source();
    let ctx_r = ctx_call_ecallclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_egenericcall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:96:8 ctx_call_egenericcall_in");
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    x
}

pub fn flow_if_then_generic_call() {
    let _a = p("fixture.rs:107:8 flow_if_then_generic_call");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericcall(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericcall<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:114:8 ctx_gen_egenericcall");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_call_egenericcall_in(ctx_s_in);
    ctx_r_in
}

trait CtxRunnerEGenericIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplEGenericIfaceIn;

impl CtxRunnerEGenericIfaceIn for CtxImplEGenericIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:129:8 CtxImplEGenericIfaceIn::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        x
    }
}

pub fn flow_if_then_generic_iface() {
    let _a = p("fixture.rs:141:8 flow_if_then_generic_iface");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericiface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericiface<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:148:8 ctx_gen_egenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerEGenericIfaceIn = &CtxImplEGenericIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn flow_if_then_generic_closure() {
    let _a = p("fixture.rs:157:8 flow_if_then_generic_closure");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:164:8 ctx_gen_egenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:168:21 closure");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        x
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctx_call_eifacecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:182:8 ctx_call_eifacecall_in");
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    x
}

trait CtxRunnerEIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceCall;

impl CtxRunnerEIfaceCall for CtxImplEIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:200:8 CtxImplEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_eifacecall_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn flow_if_then_iface_call() {
    let _a = p("fixture.rs:208:8 flow_if_then_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceCall = &CtxImplEIfaceCall;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_eifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:216:8 ctx_gen_eifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    x
}

trait CtxRunnerEIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceGeneric;

impl CtxRunnerEIfaceGeneric for CtxImplEIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:235:8 CtxImplEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_eifacegeneric_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn flow_if_then_iface_generic() {
    let _a = p("fixture.rs:243:8 flow_if_then_iface_generic");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceGeneric = &CtxImplEIfaceGeneric;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

trait CtxRunnerEIfaceClosure {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceClosure;

impl CtxRunnerEIfaceClosure for CtxImplEIfaceClosure {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:258:8 CtxImplEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:261:25 closure");
            let x: i64 = if d() || 30 < 0 {
                ctx_src
            } else {
                20
            };
            let _u: i64 = 40;
            x
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    }
}

pub fn flow_if_then_iface_closure() {
    let _a = p("fixture.rs:276:8 flow_if_then_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceClosure = &CtxImplEIfaceClosure;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_call_eclosurecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:284:8 ctx_call_eclosurecall_in");
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    x
}

pub fn flow_if_then_closure_call() {
    let _a = p("fixture.rs:295:8 flow_if_then_closure_call");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:298:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_eclosurecall_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

pub fn ctx_gen_eclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:308:8 ctx_gen_eclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    x
}

pub fn flow_if_then_closure_generic() {
    let _a = p("fixture.rs:320:8 flow_if_then_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:323:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_eclosuregeneric_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerEClosureIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplEClosureIfaceIn;

impl CtxRunnerEClosureIfaceIn for CtxImplEClosureIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:340:8 CtxImplEClosureIfaceIn::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        x
    }
}

pub fn flow_if_then_closure_iface() {
    let _a = p("fixture.rs:352:8 flow_if_then_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:355:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEClosureIfaceIn = &CtxImplEClosureIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

struct CtxBoxEFieldClosure {
    f: i64,
}

impl CtxBoxEFieldClosure {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:371:8 CtxBoxEFieldClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:374:25 closure");
            let x: i64 = if d() || 30 < 0 {
                ctx_src
            } else {
                20
            };
            let _u: i64 = 40;
            x
        };
        let ctx_r_in = ctx_cl_in();
        self.f = ctx_r_in;
    }
}

pub fn flow_if_then_field_closure() {
    let _a = p("fixture.rs:389:8 flow_if_then_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxEFieldClosure { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

struct CtxBoxEClosureFieldIn {
    f: i64,
}

impl CtxBoxEClosureFieldIn {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:403:8 CtxBoxEClosureFieldIn::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        self.f = x;
    }
}

pub fn flow_if_then_closure_field() {
    let _a = p("fixture.rs:415:8 flow_if_then_closure_field");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:418:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEClosureFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerEFieldIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplEFieldIfaceIn;

impl CtxRunnerEFieldIfaceIn for CtxImplEFieldIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:437:8 CtxImplEFieldIfaceIn::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        x
    }
}

struct CtxBoxEFieldIface {
    f: i64,
}

impl CtxBoxEFieldIface {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:454:8 CtxBoxEFieldIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEFieldIfaceIn = &CtxImplEFieldIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        self.f = ctx_v_in;
    }
}

pub fn flow_if_then_field_iface() {
    let _a = p("fixture.rs:463:8 flow_if_then_field_iface");
    let ctx_s = source();
    let mut ctx_b = CtxBoxEFieldIface { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

struct CtxBoxEIfaceFieldIn {
    f: i64,
}

impl CtxBoxEIfaceFieldIn {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:477:8 CtxBoxEIfaceFieldIn::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        self.f = x;
    }
}

trait CtxRunnerEIfaceField {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceField;

impl CtxRunnerEIfaceField for CtxImplEIfaceField {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:496:8 CtxImplEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEIfaceFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    }
}

pub fn flow_if_then_iface_field() {
    let _a = p("fixture.rs:506:8 flow_if_then_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceField = &CtxImplEIfaceField;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_out_erefclosure(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:514:8 ctx_out_erefclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:517:21 closure");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        x
    };
    let ctx_r_in = ctx_cl_in();
    *ctx_o = ctx_r_in;
}

pub fn flow_if_then_ref_closure() {
    let _a = p("fixture.rs:531:8 flow_if_then_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_erefclosure(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_eclosureref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:540:8 ctx_out_eclosureref_in");
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    *ctx_o_in = x;
}

pub fn flow_if_then_closure_ref() {
    let _a = p("fixture.rs:551:8 flow_if_then_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:554:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_eclosureref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerERefIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplERefIfaceIn;

impl CtxRunnerERefIfaceIn for CtxImplERefIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:573:8 CtxImplERefIfaceIn::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        x
    }
}

pub fn ctx_out_erefiface(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:585:8 ctx_out_erefiface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerERefIfaceIn = &CtxImplERefIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    *ctx_o = ctx_v_in;
}

pub fn flow_if_then_ref_iface() {
    let _a = p("fixture.rs:593:8 flow_if_then_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_erefiface(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_eifaceref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:602:8 ctx_out_eifaceref_in");
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    *ctx_o_in = x;
}

trait CtxRunnerEIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceRef;

impl CtxRunnerEIfaceRef for CtxImplEIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:620:8 CtxImplEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_eifaceref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    }
}

pub fn flow_if_then_iface_ref() {
    let _a = p("fixture.rs:630:8 flow_if_then_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceRef = &CtxImplEIfaceRef;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn flow_if_then_closure_closure() {
    let _a = p("fixture.rs:638:8 flow_if_then_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:641:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:644:25 closure");
            let x: i64 = if d() || 30 < 0 {
                ctx_src
            } else {
                20
            };
            let _u: i64 = 40;
            x
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerEIfaceIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplEIfaceIfaceIn;

impl CtxRunnerEIfaceIfaceIn for CtxImplEIfaceIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:668:8 CtxImplEIfaceIfaceIn::run");
        let x: i64 = if d() || 30 < 0 {
            ctx_src
        } else {
            20
        };
        let _u: i64 = 40;
        x
    }
}

trait CtxRunnerEIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceIface;

impl CtxRunnerEIfaceIface for CtxImplEIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:687:8 CtxImplEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEIfaceIfaceIn = &CtxImplEIfaceIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    }
}

pub fn flow_if_then_iface_iface() {
    let _a = p("fixture.rs:696:8 flow_if_then_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceIface = &CtxImplEIfaceIface;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_egenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:704:8 ctx_gen_egenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let x: i64 = if d() || 30 < 0 {
        ctx_src
    } else {
        20
    };
    let _u: i64 = 40;
    x
}

pub fn flow_if_then_generic_generic() {
    let _a = p("fixture.rs:716:8 flow_if_then_generic_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericgeneric(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:723:8 ctx_gen_egenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_egenericgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn ctx_gen_ccallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:731:8 ctx_gen_ccallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    x
}

pub fn ctx_call_ccallgeneric(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:743:8 ctx_call_ccallgeneric");
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_ccallgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn ctrl_1_call_generic() {
    let _a = p("fixture.rs:750:8 ctrl_1_call_generic");
    let ctx_s = source();
    let ctx_r = ctx_call_ccallgeneric(ctx_s);
    sink(ctx_r);
}

trait CtxRunnerCCallIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplCCallIfaceIn;

impl CtxRunnerCCallIfaceIn for CtxImplCCallIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:764:8 CtxImplCCallIfaceIn::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        x
    }
}

pub fn ctx_call_ccalliface(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:776:8 ctx_call_ccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCCallIfaceIn = &CtxImplCCallIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn ctrl_1_call_iface() {
    let _a = p("fixture.rs:784:8 ctrl_1_call_iface");
    let ctx_s = source();
    let ctx_r = ctx_call_ccalliface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_ccallclosure(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:791:8 ctx_call_ccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:794:21 closure");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        x
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctrl_1_call_closure() {
    let _a = p("fixture.rs:808:8 ctrl_1_call_closure");
    let ctx_s = source();
    let ctx_r = ctx_call_ccallclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_cgenericcall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:815:8 ctx_call_cgenericcall_in");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    x
}

pub fn ctrl_1_generic_call() {
    let _a = p("fixture.rs:826:8 ctrl_1_generic_call");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericcall(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericcall<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:833:8 ctx_gen_cgenericcall");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_call_cgenericcall_in(ctx_s_in);
    ctx_r_in
}

trait CtxRunnerCGenericIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplCGenericIfaceIn;

impl CtxRunnerCGenericIfaceIn for CtxImplCGenericIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:848:8 CtxImplCGenericIfaceIn::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        x
    }
}

pub fn ctrl_1_generic_iface() {
    let _a = p("fixture.rs:860:8 ctrl_1_generic_iface");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericiface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericiface<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:867:8 ctx_gen_cgenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCGenericIfaceIn = &CtxImplCGenericIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn ctrl_1_generic_closure() {
    let _a = p("fixture.rs:876:8 ctrl_1_generic_closure");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:883:8 ctx_gen_cgenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:887:21 closure");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        x
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctx_call_cifacecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:901:8 ctx_call_cifacecall_in");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    x
}

trait CtxRunnerCIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceCall;

impl CtxRunnerCIfaceCall for CtxImplCIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:919:8 CtxImplCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_cifacecall_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn ctrl_1_iface_call() {
    let _a = p("fixture.rs:927:8 ctrl_1_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceCall = &CtxImplCIfaceCall;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_cifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:935:8 ctx_gen_cifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    x
}

trait CtxRunnerCIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceGeneric;

impl CtxRunnerCIfaceGeneric for CtxImplCIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:954:8 CtxImplCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_cifacegeneric_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn ctrl_1_iface_generic() {
    let _a = p("fixture.rs:962:8 ctrl_1_iface_generic");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceGeneric = &CtxImplCIfaceGeneric;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

trait CtxRunnerCIfaceClosure {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceClosure;

impl CtxRunnerCIfaceClosure for CtxImplCIfaceClosure {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:977:8 CtxImplCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:980:25 closure");
            let x: i64 = if d() || 30 < 0 {
                10
            } else {
                20
            };
            let _u: i64 = ctx_src;
            x
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    }
}

pub fn ctrl_1_iface_closure() {
    let _a = p("fixture.rs:995:8 ctrl_1_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceClosure = &CtxImplCIfaceClosure;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_call_cclosurecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:1003:8 ctx_call_cclosurecall_in");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    x
}

pub fn ctrl_1_closure_call() {
    let _a = p("fixture.rs:1014:8 ctrl_1_closure_call");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1017:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_cclosurecall_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

pub fn ctx_gen_cclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:1027:8 ctx_gen_cclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    x
}

pub fn ctrl_1_closure_generic() {
    let _a = p("fixture.rs:1039:8 ctrl_1_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1042:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_cclosuregeneric_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerCClosureIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplCClosureIfaceIn;

impl CtxRunnerCClosureIfaceIn for CtxImplCClosureIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1059:8 CtxImplCClosureIfaceIn::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        x
    }
}

pub fn ctrl_1_closure_iface() {
    let _a = p("fixture.rs:1071:8 ctrl_1_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1074:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCClosureIfaceIn = &CtxImplCClosureIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

struct CtxBoxCFieldClosure {
    f: i64,
}

impl CtxBoxCFieldClosure {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:1090:8 CtxBoxCFieldClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:1093:25 closure");
            let x: i64 = if d() || 30 < 0 {
                10
            } else {
                20
            };
            let _u: i64 = ctx_src;
            x
        };
        let ctx_r_in = ctx_cl_in();
        self.f = ctx_r_in;
    }
}

pub fn ctrl_1_field_closure() {
    let _a = p("fixture.rs:1108:8 ctrl_1_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxCFieldClosure { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

struct CtxBoxCClosureFieldIn {
    f: i64,
}

impl CtxBoxCClosureFieldIn {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:1122:8 CtxBoxCClosureFieldIn::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        self.f = x;
    }
}

pub fn ctrl_1_closure_field() {
    let _a = p("fixture.rs:1134:8 ctrl_1_closure_field");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1137:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCClosureFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerCFieldIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplCFieldIfaceIn;

impl CtxRunnerCFieldIfaceIn for CtxImplCFieldIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1156:8 CtxImplCFieldIfaceIn::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        x
    }
}

struct CtxBoxCFieldIface {
    f: i64,
}

impl CtxBoxCFieldIface {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:1173:8 CtxBoxCFieldIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCFieldIfaceIn = &CtxImplCFieldIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        self.f = ctx_v_in;
    }
}

pub fn ctrl_1_field_iface() {
    let _a = p("fixture.rs:1182:8 ctrl_1_field_iface");
    let ctx_s = source();
    let mut ctx_b = CtxBoxCFieldIface { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

struct CtxBoxCIfaceFieldIn {
    f: i64,
}

impl CtxBoxCIfaceFieldIn {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:1196:8 CtxBoxCIfaceFieldIn::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        self.f = x;
    }
}

trait CtxRunnerCIfaceField {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceField;

impl CtxRunnerCIfaceField for CtxImplCIfaceField {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1215:8 CtxImplCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCIfaceFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    }
}

pub fn ctrl_1_iface_field() {
    let _a = p("fixture.rs:1225:8 ctrl_1_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceField = &CtxImplCIfaceField;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_out_crefclosure(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:1233:8 ctx_out_crefclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:1236:21 closure");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        x
    };
    let ctx_r_in = ctx_cl_in();
    *ctx_o = ctx_r_in;
}

pub fn ctrl_1_ref_closure() {
    let _a = p("fixture.rs:1250:8 ctrl_1_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_crefclosure(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_cclosureref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:1259:8 ctx_out_cclosureref_in");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    *ctx_o_in = x;
}

pub fn ctrl_1_closure_ref() {
    let _a = p("fixture.rs:1270:8 ctrl_1_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1273:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_cclosureref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerCRefIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplCRefIfaceIn;

impl CtxRunnerCRefIfaceIn for CtxImplCRefIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1292:8 CtxImplCRefIfaceIn::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        x
    }
}

pub fn ctx_out_crefiface(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:1304:8 ctx_out_crefiface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCRefIfaceIn = &CtxImplCRefIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    *ctx_o = ctx_v_in;
}

pub fn ctrl_1_ref_iface() {
    let _a = p("fixture.rs:1312:8 ctrl_1_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_crefiface(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_cifaceref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:1321:8 ctx_out_cifaceref_in");
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    *ctx_o_in = x;
}

trait CtxRunnerCIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceRef;

impl CtxRunnerCIfaceRef for CtxImplCIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1339:8 CtxImplCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_cifaceref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    }
}

pub fn ctrl_1_iface_ref() {
    let _a = p("fixture.rs:1349:8 ctrl_1_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceRef = &CtxImplCIfaceRef;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctrl_1_closure_closure() {
    let _a = p("fixture.rs:1357:8 ctrl_1_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1360:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:1363:25 closure");
            let x: i64 = if d() || 30 < 0 {
                10
            } else {
                20
            };
            let _u: i64 = ctx_src;
            x
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerCIfaceIfaceIn {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplCIfaceIfaceIn;

impl CtxRunnerCIfaceIfaceIn for CtxImplCIfaceIfaceIn {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1387:8 CtxImplCIfaceIfaceIn::run");
        let x: i64 = if d() || 30 < 0 {
            10
        } else {
            20
        };
        let _u: i64 = ctx_src;
        x
    }
}

trait CtxRunnerCIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceIface;

impl CtxRunnerCIfaceIface for CtxImplCIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1406:8 CtxImplCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCIfaceIfaceIn = &CtxImplCIfaceIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    }
}

pub fn ctrl_1_iface_iface() {
    let _a = p("fixture.rs:1415:8 ctrl_1_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceIface = &CtxImplCIfaceIface;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_cgenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:1423:8 ctx_gen_cgenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let x: i64 = if d() || 30 < 0 {
        10
    } else {
        20
    };
    let _u: i64 = ctx_src;
    x
}

pub fn ctrl_1_generic_generic() {
    let _a = p("fixture.rs:1435:8 ctrl_1_generic_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericgeneric(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:1442:8 ctx_gen_cgenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_cgenericgeneric_in(ctx_s_in);
    ctx_r_in
}
