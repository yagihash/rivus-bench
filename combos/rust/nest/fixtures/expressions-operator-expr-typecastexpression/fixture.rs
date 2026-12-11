use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_gen_ecallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:12:8 ctx_gen_ecallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctx_call_ecallgeneric(ctx_arg: i64) {
    let _a = p("fixture.rs:21:8 ctx_call_ecallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_ecallgeneric_in(ctx_s_in);
}

pub fn flow_operand_call_generic() {
    let _a = p("fixture.rs:27:8 flow_operand_call_generic");
    let ctx_s = source();
    ctx_call_ecallgeneric(ctx_s);
}

trait CtxRunnerECallIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplECallIfaceIn;

impl CtxRunnerECallIfaceIn for CtxImplECallIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:40:8 CtxImplECallIfaceIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn ctx_call_ecalliface(ctx_arg: i64) {
    let _a = p("fixture.rs:49:8 ctx_call_ecalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerECallIfaceIn = &CtxImplECallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_operand_call_iface() {
    let _a = p("fixture.rs:56:8 flow_operand_call_iface");
    let ctx_s = source();
    ctx_call_ecalliface(ctx_s);
}

pub fn ctx_call_ecallclosure(ctx_arg: i64) {
    let _a = p("fixture.rs:62:8 ctx_call_ecallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:65:21 closure");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    };
    ctx_cl_in();
}

pub fn flow_operand_call_closure() {
    let _a = p("fixture.rs:75:8 flow_operand_call_closure");
    let ctx_s = source();
    ctx_call_ecallclosure(ctx_s);
}

pub fn ctx_call_egenericcall_in(ctx_src: i64) {
    let _a = p("fixture.rs:81:8 ctx_call_egenericcall_in");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn flow_operand_generic_call() {
    let _a = p("fixture.rs:89:8 flow_operand_generic_call");
    let ctx_s = source();
    ctx_gen_egenericcall(ctx_s);
}

pub fn ctx_gen_egenericcall<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:95:8 ctx_gen_egenericcall");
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
        let _a = p("fixture.rs:109:8 CtxImplEGenericIfaceIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn flow_operand_generic_iface() {
    let _a = p("fixture.rs:118:8 flow_operand_generic_iface");
    let ctx_s = source();
    ctx_gen_egenericiface(ctx_s);
}

pub fn ctx_gen_egenericiface<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:124:8 ctx_gen_egenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerEGenericIfaceIn = &CtxImplEGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_operand_generic_closure() {
    let _a = p("fixture.rs:132:8 flow_operand_generic_closure");
    let ctx_s = source();
    ctx_gen_egenericclosure(ctx_s);
}

pub fn ctx_gen_egenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:138:8 ctx_gen_egenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:142:21 closure");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctx_call_eifacecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:152:8 ctx_call_eifacecall_in");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

trait CtxRunnerEIfaceCall {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceCall;

impl CtxRunnerEIfaceCall for CtxImplEIfaceCall {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:167:8 CtxImplEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_eifacecall_in(ctx_s_in);
    }
}

pub fn flow_operand_iface_call() {
    let _a = p("fixture.rs:174:8 flow_operand_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceCall = &CtxImplEIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_eifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:181:8 ctx_gen_eifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

trait CtxRunnerEIfaceGeneric {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceGeneric;

impl CtxRunnerEIfaceGeneric for CtxImplEIfaceGeneric {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:197:8 CtxImplEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_eifacegeneric_in(ctx_s_in);
    }
}

pub fn flow_operand_iface_generic() {
    let _a = p("fixture.rs:204:8 flow_operand_iface_generic");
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
        let _a = p("fixture.rs:218:8 CtxImplEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:221:25 closure");
            let a: i64 = ctx_src;
            let _k = 20;
            let r = a as u8 as i64;
            sink(r);
        };
        ctx_cl_in();
    }
}

pub fn flow_operand_iface_closure() {
    let _a = p("fixture.rs:232:8 flow_operand_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceClosure = &CtxImplEIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_eclosurecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:239:8 ctx_call_eclosurecall_in");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn flow_operand_closure_call() {
    let _a = p("fixture.rs:247:8 flow_operand_closure_call");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:250:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_eclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_eclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:258:8 ctx_gen_eclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn flow_operand_closure_generic() {
    let _a = p("fixture.rs:267:8 flow_operand_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:270:18 closure");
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
        let _a = p("fixture.rs:285:8 CtxImplEClosureIfaceIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn flow_operand_closure_iface() {
    let _a = p("fixture.rs:294:8 flow_operand_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:297:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEClosureIfaceIn = &CtxImplEClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxEFieldClosure {
    f: i64,
}

pub fn flow_operand_field_closure() {
    let _a = p("fixture.rs:310:8 flow_operand_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxEFieldClosure { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:317:21 closure");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    };
    ctx_cl_in();
}

struct CtxBoxEClosureFieldIn {
    f: i64,
}

pub fn flow_operand_closure_field() {
    let _a = p("fixture.rs:331:8 flow_operand_closure_field");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:334:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEClosureFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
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
        let _a = p("fixture.rs:355:8 CtxImplEFieldIfaceIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    }
}

struct CtxBoxEFieldIface {
    f: i64,
}

pub fn flow_operand_field_iface() {
    let _a = p("fixture.rs:368:8 flow_operand_field_iface");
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
        let _a = p("fixture.rs:390:8 CtxImplEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEIfaceFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn flow_operand_iface_field() {
    let _a = p("fixture.rs:403:8 flow_operand_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceField = &CtxImplEIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_erefclosure(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:410:8 ctx_store_erefclosure");
    *ctx_p = ctx_v;
}

pub fn flow_operand_ref_closure() {
    let _a = p("fixture.rs:415:8 flow_operand_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_erefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:422:21 closure");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctx_store_eclosureref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:432:8 ctx_store_eclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn flow_operand_closure_ref() {
    let _a = p("fixture.rs:437:8 flow_operand_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:440:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_eclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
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
        let _a = p("fixture.rs:461:8 CtxImplERefIfaceIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn ctx_store_erefiface(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:470:8 ctx_store_erefiface");
    *ctx_p = ctx_v;
}

pub fn flow_operand_ref_iface() {
    let _a = p("fixture.rs:475:8 flow_operand_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_erefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerERefIfaceIn = &CtxImplERefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_eifaceref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:486:8 ctx_store_eifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerEIfaceRef {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceRef;

impl CtxRunnerEIfaceRef for CtxImplEIfaceRef {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:498:8 CtxImplEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_eifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn flow_operand_iface_ref() {
    let _a = p("fixture.rs:511:8 flow_operand_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceRef = &CtxImplEIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn flow_operand_closure_closure() {
    let _a = p("fixture.rs:518:8 flow_operand_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:521:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:524:25 closure");
            let a: i64 = ctx_src;
            let _k = 20;
            let r = a as u8 as i64;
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
        let _a = p("fixture.rs:543:8 CtxImplEIfaceIfaceIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        sink(r);
    }
}

trait CtxRunnerEIfaceIface {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceIface;

impl CtxRunnerEIfaceIface for CtxImplEIfaceIface {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:559:8 CtxImplEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEIfaceIfaceIn = &CtxImplEIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn flow_operand_iface_iface() {
    let _a = p("fixture.rs:567:8 flow_operand_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceIface = &CtxImplEIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_egenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:574:8 ctx_gen_egenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    sink(r);
}

pub fn flow_operand_generic_generic() {
    let _a = p("fixture.rs:583:8 flow_operand_generic_generic");
    let ctx_s = source();
    ctx_gen_egenericgeneric(ctx_s);
}

pub fn ctx_gen_egenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:589:8 ctx_gen_egenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_egenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_ccallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:596:8 ctx_gen_ccallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctx_call_ccallgeneric(ctx_arg: i64) {
    let _a = p("fixture.rs:605:8 ctx_call_ccallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_ccallgeneric_in(ctx_s_in);
}

pub fn ctrl_1_call_generic() {
    let _a = p("fixture.rs:611:8 ctrl_1_call_generic");
    let ctx_s = source();
    ctx_call_ccallgeneric(ctx_s);
}

trait CtxRunnerCCallIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCCallIfaceIn;

impl CtxRunnerCCallIfaceIn for CtxImplCCallIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:624:8 CtxImplCCallIfaceIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn ctx_call_ccalliface(ctx_arg: i64) {
    let _a = p("fixture.rs:633:8 ctx_call_ccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCCallIfaceIn = &CtxImplCCallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_1_call_iface() {
    let _a = p("fixture.rs:640:8 ctrl_1_call_iface");
    let ctx_s = source();
    ctx_call_ccalliface(ctx_s);
}

pub fn ctx_call_ccallclosure(ctx_arg: i64) {
    let _a = p("fixture.rs:646:8 ctx_call_ccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:649:21 closure");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctrl_1_call_closure() {
    let _a = p("fixture.rs:659:8 ctrl_1_call_closure");
    let ctx_s = source();
    ctx_call_ccallclosure(ctx_s);
}

pub fn ctx_call_cgenericcall_in(ctx_src: i64) {
    let _a = p("fixture.rs:665:8 ctx_call_cgenericcall_in");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctrl_1_generic_call() {
    let _a = p("fixture.rs:673:8 ctrl_1_generic_call");
    let ctx_s = source();
    ctx_gen_cgenericcall(ctx_s);
}

pub fn ctx_gen_cgenericcall<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:679:8 ctx_gen_cgenericcall");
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
        let _a = p("fixture.rs:693:8 CtxImplCGenericIfaceIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn ctrl_1_generic_iface() {
    let _a = p("fixture.rs:702:8 ctrl_1_generic_iface");
    let ctx_s = source();
    ctx_gen_cgenericiface(ctx_s);
}

pub fn ctx_gen_cgenericiface<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:708:8 ctx_gen_cgenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCGenericIfaceIn = &CtxImplCGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_1_generic_closure() {
    let _a = p("fixture.rs:716:8 ctrl_1_generic_closure");
    let ctx_s = source();
    ctx_gen_cgenericclosure(ctx_s);
}

pub fn ctx_gen_cgenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:722:8 ctx_gen_cgenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:726:21 closure");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctx_call_cifacecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:736:8 ctx_call_cifacecall_in");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
}

trait CtxRunnerCIfaceCall {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceCall;

impl CtxRunnerCIfaceCall for CtxImplCIfaceCall {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:751:8 CtxImplCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_cifacecall_in(ctx_s_in);
    }
}

pub fn ctrl_1_iface_call() {
    let _a = p("fixture.rs:758:8 ctrl_1_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceCall = &CtxImplCIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_cifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:765:8 ctx_gen_cifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
}

trait CtxRunnerCIfaceGeneric {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceGeneric;

impl CtxRunnerCIfaceGeneric for CtxImplCIfaceGeneric {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:781:8 CtxImplCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_cifacegeneric_in(ctx_s_in);
    }
}

pub fn ctrl_1_iface_generic() {
    let _a = p("fixture.rs:788:8 ctrl_1_iface_generic");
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
        let _a = p("fixture.rs:802:8 CtxImplCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:805:25 closure");
            let a: i64 = 10;
            let _k = ctx_src;
            let r = a as u8 as i64;
            sink(r);
        };
        ctx_cl_in();
    }
}

pub fn ctrl_1_iface_closure() {
    let _a = p("fixture.rs:816:8 ctrl_1_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceClosure = &CtxImplCIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_cclosurecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:823:8 ctx_call_cclosurecall_in");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctrl_1_closure_call() {
    let _a = p("fixture.rs:831:8 ctrl_1_closure_call");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:834:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_cclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_cclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:842:8 ctx_gen_cclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctrl_1_closure_generic() {
    let _a = p("fixture.rs:851:8 ctrl_1_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:854:18 closure");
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
        let _a = p("fixture.rs:869:8 CtxImplCClosureIfaceIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn ctrl_1_closure_iface() {
    let _a = p("fixture.rs:878:8 ctrl_1_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:881:18 closure");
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
    let _a = p("fixture.rs:894:8 ctrl_1_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxCFieldClosure { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:901:21 closure");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        sink(r);
    };
    ctx_cl_in();
}

struct CtxBoxCClosureFieldIn {
    f: i64,
}

pub fn ctrl_1_closure_field() {
    let _a = p("fixture.rs:915:8 ctrl_1_closure_field");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:918:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCClosureFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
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
        let _a = p("fixture.rs:939:8 CtxImplCFieldIfaceIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        sink(r);
    }
}

struct CtxBoxCFieldIface {
    f: i64,
}

pub fn ctrl_1_field_iface() {
    let _a = p("fixture.rs:952:8 ctrl_1_field_iface");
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
        let _a = p("fixture.rs:974:8 CtxImplCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCIfaceFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn ctrl_1_iface_field() {
    let _a = p("fixture.rs:987:8 ctrl_1_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceField = &CtxImplCIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_crefclosure(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:994:8 ctx_store_crefclosure");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref_closure() {
    let _a = p("fixture.rs:999:8 ctrl_1_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_crefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1006:21 closure");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctx_store_cclosureref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:1016:8 ctx_store_cclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn ctrl_1_closure_ref() {
    let _a = p("fixture.rs:1021:8 ctrl_1_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1024:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_cclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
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
        let _a = p("fixture.rs:1045:8 CtxImplCRefIfaceIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn ctx_store_crefiface(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:1054:8 ctx_store_crefiface");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref_iface() {
    let _a = p("fixture.rs:1059:8 ctrl_1_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_crefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCRefIfaceIn = &CtxImplCRefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_cifaceref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:1070:8 ctx_store_cifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerCIfaceRef {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceRef;

impl CtxRunnerCIfaceRef for CtxImplCIfaceRef {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1082:8 CtxImplCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_cifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        sink(r);
    }
}

pub fn ctrl_1_iface_ref() {
    let _a = p("fixture.rs:1095:8 ctrl_1_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceRef = &CtxImplCIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn ctrl_1_closure_closure() {
    let _a = p("fixture.rs:1102:8 ctrl_1_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1105:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1108:25 closure");
            let a: i64 = 10;
            let _k = ctx_src;
            let r = a as u8 as i64;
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
        let _a = p("fixture.rs:1127:8 CtxImplCIfaceIfaceIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        sink(r);
    }
}

trait CtxRunnerCIfaceIface {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceIface;

impl CtxRunnerCIfaceIface for CtxImplCIfaceIface {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1143:8 CtxImplCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCIfaceIfaceIn = &CtxImplCIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn ctrl_1_iface_iface() {
    let _a = p("fixture.rs:1151:8 ctrl_1_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceIface = &CtxImplCIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_cgenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1158:8 ctx_gen_cgenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    sink(r);
}

pub fn ctrl_1_generic_generic() {
    let _a = p("fixture.rs:1167:8 ctrl_1_generic_generic");
    let ctx_s = source();
    ctx_gen_cgenericgeneric(ctx_s);
}

pub fn ctx_gen_cgenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1173:8 ctx_gen_cgenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_cgenericgeneric_in(ctx_s_in);
}
