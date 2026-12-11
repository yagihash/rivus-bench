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
    x
}

pub fn ctx_call_ecallgeneric(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:28:8 ctx_call_ecallgeneric");
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_ecallgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn flow_arm_first_call_generic() {
    let _a = p("fixture.rs:35:8 flow_arm_first_call_generic");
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
        let _a = p("fixture.rs:49:8 CtxImplECallIfaceIn::run");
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
        x
    }
}

pub fn ctx_call_ecalliface(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:65:8 ctx_call_ecalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerECallIfaceIn = &CtxImplECallIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn flow_arm_first_call_iface() {
    let _a = p("fixture.rs:73:8 flow_arm_first_call_iface");
    let ctx_s = source();
    let ctx_r = ctx_call_ecalliface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_ecallclosure(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:80:8 ctx_call_ecallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:83:21 closure");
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
        x
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn flow_arm_first_call_closure() {
    let _a = p("fixture.rs:101:8 flow_arm_first_call_closure");
    let ctx_s = source();
    let ctx_r = ctx_call_ecallclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_egenericcall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:108:8 ctx_call_egenericcall_in");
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
    x
}

pub fn flow_arm_first_generic_call() {
    let _a = p("fixture.rs:123:8 flow_arm_first_generic_call");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericcall(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericcall<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:130:8 ctx_gen_egenericcall");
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
        let _a = p("fixture.rs:145:8 CtxImplEGenericIfaceIn::run");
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
        x
    }
}

pub fn flow_arm_first_generic_iface() {
    let _a = p("fixture.rs:161:8 flow_arm_first_generic_iface");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericiface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericiface<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:168:8 ctx_gen_egenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerEGenericIfaceIn = &CtxImplEGenericIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn flow_arm_first_generic_closure() {
    let _a = p("fixture.rs:177:8 flow_arm_first_generic_closure");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:184:8 ctx_gen_egenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:188:21 closure");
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
        x
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctx_call_eifacecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:206:8 ctx_call_eifacecall_in");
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
    x
}

trait CtxRunnerEIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceCall;

impl CtxRunnerEIfaceCall for CtxImplEIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:228:8 CtxImplEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_eifacecall_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn flow_arm_first_iface_call() {
    let _a = p("fixture.rs:236:8 flow_arm_first_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceCall = &CtxImplEIfaceCall;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_eifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:244:8 ctx_gen_eifacegeneric_in");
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
    x
}

trait CtxRunnerEIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceGeneric;

impl CtxRunnerEIfaceGeneric for CtxImplEIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:267:8 CtxImplEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_eifacegeneric_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn flow_arm_first_iface_generic() {
    let _a = p("fixture.rs:275:8 flow_arm_first_iface_generic");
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
        let _a = p("fixture.rs:290:8 CtxImplEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:293:25 closure");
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
            x
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    }
}

pub fn flow_arm_first_iface_closure() {
    let _a = p("fixture.rs:312:8 flow_arm_first_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceClosure = &CtxImplEIfaceClosure;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_call_eclosurecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:320:8 ctx_call_eclosurecall_in");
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
    x
}

pub fn flow_arm_first_closure_call() {
    let _a = p("fixture.rs:335:8 flow_arm_first_closure_call");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:338:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_eclosurecall_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

pub fn ctx_gen_eclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:348:8 ctx_gen_eclosuregeneric_in");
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
    x
}

pub fn flow_arm_first_closure_generic() {
    let _a = p("fixture.rs:364:8 flow_arm_first_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:367:18 closure");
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
        let _a = p("fixture.rs:384:8 CtxImplEClosureIfaceIn::run");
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
        x
    }
}

pub fn flow_arm_first_closure_iface() {
    let _a = p("fixture.rs:400:8 flow_arm_first_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:403:18 closure");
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
        let _a = p("fixture.rs:419:8 CtxBoxEFieldClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:422:25 closure");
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
            x
        };
        let ctx_r_in = ctx_cl_in();
        self.f = ctx_r_in;
    }
}

pub fn flow_arm_first_field_closure() {
    let _a = p("fixture.rs:441:8 flow_arm_first_field_closure");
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
        let _a = p("fixture.rs:455:8 CtxBoxEClosureFieldIn::run");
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
        self.f = x;
    }
}

pub fn flow_arm_first_closure_field() {
    let _a = p("fixture.rs:471:8 flow_arm_first_closure_field");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:474:18 closure");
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
        let _a = p("fixture.rs:493:8 CtxImplEFieldIfaceIn::run");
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
        x
    }
}

struct CtxBoxEFieldIface {
    f: i64,
}

impl CtxBoxEFieldIface {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:514:8 CtxBoxEFieldIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEFieldIfaceIn = &CtxImplEFieldIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        self.f = ctx_v_in;
    }
}

pub fn flow_arm_first_field_iface() {
    let _a = p("fixture.rs:523:8 flow_arm_first_field_iface");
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
        let _a = p("fixture.rs:537:8 CtxBoxEIfaceFieldIn::run");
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
        self.f = x;
    }
}

trait CtxRunnerEIfaceField {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceField;

impl CtxRunnerEIfaceField for CtxImplEIfaceField {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:560:8 CtxImplEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEIfaceFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    }
}

pub fn flow_arm_first_iface_field() {
    let _a = p("fixture.rs:570:8 flow_arm_first_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceField = &CtxImplEIfaceField;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_out_erefclosure(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:578:8 ctx_out_erefclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:581:21 closure");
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
        x
    };
    let ctx_r_in = ctx_cl_in();
    *ctx_o = ctx_r_in;
}

pub fn flow_arm_first_ref_closure() {
    let _a = p("fixture.rs:599:8 flow_arm_first_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_erefclosure(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_eclosureref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:608:8 ctx_out_eclosureref_in");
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
    *ctx_o_in = x;
}

pub fn flow_arm_first_closure_ref() {
    let _a = p("fixture.rs:623:8 flow_arm_first_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:626:18 closure");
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
        let _a = p("fixture.rs:645:8 CtxImplERefIfaceIn::run");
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
        x
    }
}

pub fn ctx_out_erefiface(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:661:8 ctx_out_erefiface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerERefIfaceIn = &CtxImplERefIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    *ctx_o = ctx_v_in;
}

pub fn flow_arm_first_ref_iface() {
    let _a = p("fixture.rs:669:8 flow_arm_first_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_erefiface(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_eifaceref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:678:8 ctx_out_eifaceref_in");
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
    *ctx_o_in = x;
}

trait CtxRunnerEIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceRef;

impl CtxRunnerEIfaceRef for CtxImplEIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:700:8 CtxImplEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_eifaceref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    }
}

pub fn flow_arm_first_iface_ref() {
    let _a = p("fixture.rs:710:8 flow_arm_first_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceRef = &CtxImplEIfaceRef;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn flow_arm_first_closure_closure() {
    let _a = p("fixture.rs:718:8 flow_arm_first_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:721:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:724:25 closure");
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
        let _a = p("fixture.rs:752:8 CtxImplEIfaceIfaceIn::run");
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
        x
    }
}

trait CtxRunnerEIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceIface;

impl CtxRunnerEIfaceIface for CtxImplEIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:775:8 CtxImplEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEIfaceIfaceIn = &CtxImplEIfaceIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    }
}

pub fn flow_arm_first_iface_iface() {
    let _a = p("fixture.rs:784:8 flow_arm_first_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceIface = &CtxImplEIfaceIface;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_egenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:792:8 ctx_gen_egenericgeneric_in");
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
    x
}

pub fn flow_arm_first_generic_generic() {
    let _a = p("fixture.rs:808:8 flow_arm_first_generic_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericgeneric(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:815:8 ctx_gen_egenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_egenericgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn ctx_gen_ccallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:823:8 ctx_gen_ccallgeneric_in");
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
    x
}

pub fn ctx_call_ccallgeneric(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:839:8 ctx_call_ccallgeneric");
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_ccallgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn ctrl_1_call_generic() {
    let _a = p("fixture.rs:846:8 ctrl_1_call_generic");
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
        let _a = p("fixture.rs:860:8 CtxImplCCallIfaceIn::run");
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
        x
    }
}

pub fn ctx_call_ccalliface(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:876:8 ctx_call_ccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCCallIfaceIn = &CtxImplCCallIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn ctrl_1_call_iface() {
    let _a = p("fixture.rs:884:8 ctrl_1_call_iface");
    let ctx_s = source();
    let ctx_r = ctx_call_ccalliface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_ccallclosure(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:891:8 ctx_call_ccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:894:21 closure");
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
        x
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctrl_1_call_closure() {
    let _a = p("fixture.rs:912:8 ctrl_1_call_closure");
    let ctx_s = source();
    let ctx_r = ctx_call_ccallclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_cgenericcall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:919:8 ctx_call_cgenericcall_in");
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
    x
}

pub fn ctrl_1_generic_call() {
    let _a = p("fixture.rs:934:8 ctrl_1_generic_call");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericcall(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericcall<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:941:8 ctx_gen_cgenericcall");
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
        let _a = p("fixture.rs:956:8 CtxImplCGenericIfaceIn::run");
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
        x
    }
}

pub fn ctrl_1_generic_iface() {
    let _a = p("fixture.rs:972:8 ctrl_1_generic_iface");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericiface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericiface<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:979:8 ctx_gen_cgenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCGenericIfaceIn = &CtxImplCGenericIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn ctrl_1_generic_closure() {
    let _a = p("fixture.rs:988:8 ctrl_1_generic_closure");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:995:8 ctx_gen_cgenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:999:21 closure");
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
        x
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctx_call_cifacecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:1017:8 ctx_call_cifacecall_in");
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
    x
}

trait CtxRunnerCIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceCall;

impl CtxRunnerCIfaceCall for CtxImplCIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1039:8 CtxImplCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_cifacecall_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn ctrl_1_iface_call() {
    let _a = p("fixture.rs:1047:8 ctrl_1_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceCall = &CtxImplCIfaceCall;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_cifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:1055:8 ctx_gen_cifacegeneric_in");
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
    x
}

trait CtxRunnerCIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceGeneric;

impl CtxRunnerCIfaceGeneric for CtxImplCIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1078:8 CtxImplCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_cifacegeneric_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn ctrl_1_iface_generic() {
    let _a = p("fixture.rs:1086:8 ctrl_1_iface_generic");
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
        let _a = p("fixture.rs:1101:8 CtxImplCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:1104:25 closure");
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
            x
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    }
}

pub fn ctrl_1_iface_closure() {
    let _a = p("fixture.rs:1123:8 ctrl_1_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceClosure = &CtxImplCIfaceClosure;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_call_cclosurecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:1131:8 ctx_call_cclosurecall_in");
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
    x
}

pub fn ctrl_1_closure_call() {
    let _a = p("fixture.rs:1146:8 ctrl_1_closure_call");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1149:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_cclosurecall_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

pub fn ctx_gen_cclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:1159:8 ctx_gen_cclosuregeneric_in");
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
    x
}

pub fn ctrl_1_closure_generic() {
    let _a = p("fixture.rs:1175:8 ctrl_1_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1178:18 closure");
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
        let _a = p("fixture.rs:1195:8 CtxImplCClosureIfaceIn::run");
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
        x
    }
}

pub fn ctrl_1_closure_iface() {
    let _a = p("fixture.rs:1211:8 ctrl_1_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1214:18 closure");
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
        let _a = p("fixture.rs:1230:8 CtxBoxCFieldClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:1233:25 closure");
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
            x
        };
        let ctx_r_in = ctx_cl_in();
        self.f = ctx_r_in;
    }
}

pub fn ctrl_1_field_closure() {
    let _a = p("fixture.rs:1252:8 ctrl_1_field_closure");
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
        let _a = p("fixture.rs:1266:8 CtxBoxCClosureFieldIn::run");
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
        self.f = x;
    }
}

pub fn ctrl_1_closure_field() {
    let _a = p("fixture.rs:1282:8 ctrl_1_closure_field");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1285:18 closure");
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
        let _a = p("fixture.rs:1304:8 CtxImplCFieldIfaceIn::run");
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
        x
    }
}

struct CtxBoxCFieldIface {
    f: i64,
}

impl CtxBoxCFieldIface {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:1325:8 CtxBoxCFieldIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCFieldIfaceIn = &CtxImplCFieldIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        self.f = ctx_v_in;
    }
}

pub fn ctrl_1_field_iface() {
    let _a = p("fixture.rs:1334:8 ctrl_1_field_iface");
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
        let _a = p("fixture.rs:1348:8 CtxBoxCIfaceFieldIn::run");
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
        self.f = x;
    }
}

trait CtxRunnerCIfaceField {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceField;

impl CtxRunnerCIfaceField for CtxImplCIfaceField {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1371:8 CtxImplCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCIfaceFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    }
}

pub fn ctrl_1_iface_field() {
    let _a = p("fixture.rs:1381:8 ctrl_1_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceField = &CtxImplCIfaceField;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_out_crefclosure(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:1389:8 ctx_out_crefclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:1392:21 closure");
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
        x
    };
    let ctx_r_in = ctx_cl_in();
    *ctx_o = ctx_r_in;
}

pub fn ctrl_1_ref_closure() {
    let _a = p("fixture.rs:1410:8 ctrl_1_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_crefclosure(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_cclosureref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:1419:8 ctx_out_cclosureref_in");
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
    *ctx_o_in = x;
}

pub fn ctrl_1_closure_ref() {
    let _a = p("fixture.rs:1434:8 ctrl_1_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1437:18 closure");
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
        let _a = p("fixture.rs:1456:8 CtxImplCRefIfaceIn::run");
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
        x
    }
}

pub fn ctx_out_crefiface(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:1472:8 ctx_out_crefiface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCRefIfaceIn = &CtxImplCRefIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    *ctx_o = ctx_v_in;
}

pub fn ctrl_1_ref_iface() {
    let _a = p("fixture.rs:1480:8 ctrl_1_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_crefiface(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_cifaceref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:1489:8 ctx_out_cifaceref_in");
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
    *ctx_o_in = x;
}

trait CtxRunnerCIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceRef;

impl CtxRunnerCIfaceRef for CtxImplCIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1511:8 CtxImplCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_cifaceref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    }
}

pub fn ctrl_1_iface_ref() {
    let _a = p("fixture.rs:1521:8 ctrl_1_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceRef = &CtxImplCIfaceRef;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctrl_1_closure_closure() {
    let _a = p("fixture.rs:1529:8 ctrl_1_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1532:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:1535:25 closure");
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
        let _a = p("fixture.rs:1563:8 CtxImplCIfaceIfaceIn::run");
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
        x
    }
}

trait CtxRunnerCIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceIface;

impl CtxRunnerCIfaceIface for CtxImplCIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1586:8 CtxImplCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCIfaceIfaceIn = &CtxImplCIfaceIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    }
}

pub fn ctrl_1_iface_iface() {
    let _a = p("fixture.rs:1595:8 ctrl_1_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceIface = &CtxImplCIfaceIface;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_cgenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:1603:8 ctx_gen_cgenericgeneric_in");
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
    x
}

pub fn ctrl_1_generic_generic() {
    let _a = p("fixture.rs:1619:8 ctrl_1_generic_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericgeneric(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:1626:8 ctx_gen_cgenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_cgenericgeneric_in(ctx_s_in);
    ctx_r_in
}
