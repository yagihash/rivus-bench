use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn ctx_gen_ecallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:12:8 ctx_gen_ecallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let mut x: i64 = 10;
    let w = x;
    x = ctx_src;
    sink(x);
}

pub fn ctx_call_ecallgeneric(ctx_arg: i64) {
    let _a = p("fixture.rs:21:8 ctx_call_ecallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_ecallgeneric_in(ctx_s_in);
}

pub fn flow_assign_call_generic() {
    let _a = p("fixture.rs:27:8 flow_assign_call_generic");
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
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
        sink(x);
    }
}

pub fn ctx_call_ecalliface(ctx_arg: i64) {
    let _a = p("fixture.rs:49:8 ctx_call_ecalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerECallIfaceIn = &CtxImplECallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_assign_call_iface() {
    let _a = p("fixture.rs:56:8 flow_assign_call_iface");
    let ctx_s = source();
    ctx_call_ecalliface(ctx_s);
}

pub fn ctx_call_ecallclosure(ctx_arg: i64) {
    let _a = p("fixture.rs:62:8 ctx_call_ecallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:65:21 closure");
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
        sink(x);
    };
    ctx_cl_in();
}

pub fn flow_assign_call_closure() {
    let _a = p("fixture.rs:75:8 flow_assign_call_closure");
    let ctx_s = source();
    ctx_call_ecallclosure(ctx_s);
}

pub fn ctx_call_egenericcall_in(ctx_src: i64) {
    let _a = p("fixture.rs:81:8 ctx_call_egenericcall_in");
    let mut x: i64 = 10;
    let w = x;
    x = ctx_src;
    sink(x);
}

pub fn flow_assign_generic_call() {
    let _a = p("fixture.rs:89:8 flow_assign_generic_call");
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
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
        sink(x);
    }
}

pub fn flow_assign_generic_iface() {
    let _a = p("fixture.rs:118:8 flow_assign_generic_iface");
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

pub fn flow_assign_generic_closure() {
    let _a = p("fixture.rs:132:8 flow_assign_generic_closure");
    let ctx_s = source();
    ctx_gen_egenericclosure(ctx_s);
}

pub fn ctx_gen_egenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:138:8 ctx_gen_egenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:142:21 closure");
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
        sink(x);
    };
    ctx_cl_in();
}

pub fn ctx_call_eifacecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:152:8 ctx_call_eifacecall_in");
    let mut x: i64 = 10;
    let w = x;
    x = ctx_src;
    sink(x);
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

pub fn flow_assign_iface_call() {
    let _a = p("fixture.rs:174:8 flow_assign_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceCall = &CtxImplEIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_eifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:181:8 ctx_gen_eifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let mut x: i64 = 10;
    let w = x;
    x = ctx_src;
    sink(x);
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

pub fn flow_assign_iface_generic() {
    let _a = p("fixture.rs:204:8 flow_assign_iface_generic");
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
            let mut x: i64 = 10;
            let w = x;
            x = ctx_src;
            sink(x);
        };
        ctx_cl_in();
    }
}

pub fn flow_assign_iface_closure() {
    let _a = p("fixture.rs:232:8 flow_assign_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceClosure = &CtxImplEIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_eclosurecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:239:8 ctx_call_eclosurecall_in");
    let mut x: i64 = 10;
    let w = x;
    x = ctx_src;
    sink(x);
}

pub fn flow_assign_closure_call() {
    let _a = p("fixture.rs:247:8 flow_assign_closure_call");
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
    let mut x: i64 = 10;
    let w = x;
    x = ctx_src;
    sink(x);
}

pub fn flow_assign_closure_generic() {
    let _a = p("fixture.rs:267:8 flow_assign_closure_generic");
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
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
        sink(x);
    }
}

pub fn flow_assign_closure_iface() {
    let _a = p("fixture.rs:294:8 flow_assign_closure_iface");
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

pub fn flow_assign_field_closure() {
    let _a = p("fixture.rs:310:8 flow_assign_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxEFieldClosure { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:317:21 closure");
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
        sink(x);
    };
    ctx_cl_in();
}

struct CtxBoxEClosureFieldIn {
    f: i64,
}

pub fn flow_assign_closure_field() {
    let _a = p("fixture.rs:331:8 flow_assign_closure_field");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:334:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEClosureFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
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
        let _a = p("fixture.rs:355:8 CtxImplEFieldIfaceIn::run");
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
        sink(x);
    }
}

struct CtxBoxEFieldIface {
    f: i64,
}

pub fn flow_assign_field_iface() {
    let _a = p("fixture.rs:368:8 flow_assign_field_iface");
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
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
        sink(x);
    }
}

pub fn flow_assign_iface_field() {
    let _a = p("fixture.rs:403:8 flow_assign_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceField = &CtxImplEIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_erefclosure(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:410:8 ctx_store_erefclosure");
    *ctx_p = ctx_v;
}

pub fn flow_assign_ref_closure() {
    let _a = p("fixture.rs:415:8 flow_assign_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_erefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:422:21 closure");
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
        sink(x);
    };
    ctx_cl_in();
}

pub fn ctx_store_eclosureref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:432:8 ctx_store_eclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn flow_assign_closure_ref() {
    let _a = p("fixture.rs:437:8 flow_assign_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:440:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_eclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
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
        let _a = p("fixture.rs:461:8 CtxImplERefIfaceIn::run");
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
        sink(x);
    }
}

pub fn ctx_store_erefiface(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:470:8 ctx_store_erefiface");
    *ctx_p = ctx_v;
}

pub fn flow_assign_ref_iface() {
    let _a = p("fixture.rs:475:8 flow_assign_ref_iface");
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
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
        sink(x);
    }
}

pub fn flow_assign_iface_ref() {
    let _a = p("fixture.rs:511:8 flow_assign_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceRef = &CtxImplEIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn flow_assign_closure_closure() {
    let _a = p("fixture.rs:518:8 flow_assign_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:521:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:524:25 closure");
            let mut x: i64 = 10;
            let w = x;
            x = ctx_src;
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
        let _a = p("fixture.rs:543:8 CtxImplEIfaceIfaceIn::run");
        let mut x: i64 = 10;
        let w = x;
        x = ctx_src;
        sink(x);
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

pub fn flow_assign_iface_iface() {
    let _a = p("fixture.rs:567:8 flow_assign_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceIface = &CtxImplEIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_egenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:574:8 ctx_gen_egenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let mut x: i64 = 10;
    let w = x;
    x = ctx_src;
    sink(x);
}

pub fn flow_assign_generic_generic() {
    let _a = p("fixture.rs:583:8 flow_assign_generic_generic");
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
    let mut x: i64 = ctx_src;
    let w = x;
    x = 20;
    sink(x);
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
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
        sink(x);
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
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
        sink(x);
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
    let mut x: i64 = ctx_src;
    let w = x;
    x = 20;
    sink(x);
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
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
        sink(x);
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
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
        sink(x);
    };
    ctx_cl_in();
}

pub fn ctx_call_cifacecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:736:8 ctx_call_cifacecall_in");
    let mut x: i64 = ctx_src;
    let w = x;
    x = 20;
    sink(x);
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
    let mut x: i64 = ctx_src;
    let w = x;
    x = 20;
    sink(x);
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
            let mut x: i64 = ctx_src;
            let w = x;
            x = 20;
            sink(x);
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
    let mut x: i64 = ctx_src;
    let w = x;
    x = 20;
    sink(x);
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
    let mut x: i64 = ctx_src;
    let w = x;
    x = 20;
    sink(x);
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
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
        sink(x);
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
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
        sink(x);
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
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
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
        let _a = p("fixture.rs:939:8 CtxImplCFieldIfaceIn::run");
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
        sink(x);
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
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
        sink(x);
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
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
        sink(x);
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
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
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
        let _a = p("fixture.rs:1045:8 CtxImplCRefIfaceIn::run");
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
        sink(x);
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
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
        sink(x);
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
            let mut x: i64 = ctx_src;
            let w = x;
            x = 20;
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
        let _a = p("fixture.rs:1127:8 CtxImplCIfaceIfaceIn::run");
        let mut x: i64 = ctx_src;
        let w = x;
        x = 20;
        sink(x);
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
    let mut x: i64 = ctx_src;
    let w = x;
    x = 20;
    sink(x);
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

pub fn ctx_gen_secallgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1180:8 ctx_gen_secallgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let mut x: String = "c10".to_string();
    let w = x;
    x = ctx_src;
    sink_string(x);
}

pub fn ctx_call_secallgeneric(ctx_arg: String) {
    let _a = p("fixture.rs:1189:8 ctx_call_secallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_secallgeneric_in(ctx_s_in);
}

pub fn flow_assign_string_call_generic() {
    let _a = p("fixture.rs:1195:8 flow_assign_string_call_generic");
    let ctx_s = source_string();
    ctx_call_secallgeneric(ctx_s);
}

trait CtxRunnerSECallIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSECallIfaceIn;

impl CtxRunnerSECallIfaceIn for CtxImplSECallIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1208:8 CtxImplSECallIfaceIn::run");
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
        sink_string(x);
    }
}

pub fn ctx_call_secalliface(ctx_arg: String) {
    let _a = p("fixture.rs:1217:8 ctx_call_secalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSECallIfaceIn = &CtxImplSECallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_assign_string_call_iface() {
    let _a = p("fixture.rs:1224:8 flow_assign_string_call_iface");
    let ctx_s = source_string();
    ctx_call_secalliface(ctx_s);
}

pub fn ctx_call_secallclosure(ctx_arg: String) {
    let _a = p("fixture.rs:1230:8 ctx_call_secallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1233:21 closure");
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
        sink_string(x);
    };
    ctx_cl_in();
}

pub fn flow_assign_string_call_closure() {
    let _a = p("fixture.rs:1243:8 flow_assign_string_call_closure");
    let ctx_s = source_string();
    ctx_call_secallclosure(ctx_s);
}

pub fn ctx_call_segenericcall_in(ctx_src: String) {
    let _a = p("fixture.rs:1249:8 ctx_call_segenericcall_in");
    let mut x: String = "c10".to_string();
    let w = x;
    x = ctx_src;
    sink_string(x);
}

pub fn flow_assign_string_generic_call() {
    let _a = p("fixture.rs:1257:8 flow_assign_string_generic_call");
    let ctx_s = source_string();
    ctx_gen_segenericcall(ctx_s);
}

pub fn ctx_gen_segenericcall<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1263:8 ctx_gen_segenericcall");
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
        let _a = p("fixture.rs:1277:8 CtxImplSEGenericIfaceIn::run");
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
        sink_string(x);
    }
}

pub fn flow_assign_string_generic_iface() {
    let _a = p("fixture.rs:1286:8 flow_assign_string_generic_iface");
    let ctx_s = source_string();
    ctx_gen_segenericiface(ctx_s);
}

pub fn ctx_gen_segenericiface<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1292:8 ctx_gen_segenericiface");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSEGenericIfaceIn = &CtxImplSEGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_assign_string_generic_closure() {
    let _a = p("fixture.rs:1300:8 flow_assign_string_generic_closure");
    let ctx_s = source_string();
    ctx_gen_segenericclosure(ctx_s);
}

pub fn ctx_gen_segenericclosure<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1306:8 ctx_gen_segenericclosure");
    let ctx_arg: String = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1310:21 closure");
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
        sink_string(x);
    };
    ctx_cl_in();
}

pub fn ctx_call_seifacecall_in(ctx_src: String) {
    let _a = p("fixture.rs:1320:8 ctx_call_seifacecall_in");
    let mut x: String = "c10".to_string();
    let w = x;
    x = ctx_src;
    sink_string(x);
}

trait CtxRunnerSEIfaceCall {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceCall;

impl CtxRunnerSEIfaceCall for CtxImplSEIfaceCall {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1335:8 CtxImplSEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_seifacecall_in(ctx_s_in);
    }
}

pub fn flow_assign_string_iface_call() {
    let _a = p("fixture.rs:1342:8 flow_assign_string_iface_call");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceCall = &CtxImplSEIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_seifacegeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1349:8 ctx_gen_seifacegeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let mut x: String = "c10".to_string();
    let w = x;
    x = ctx_src;
    sink_string(x);
}

trait CtxRunnerSEIfaceGeneric {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceGeneric;

impl CtxRunnerSEIfaceGeneric for CtxImplSEIfaceGeneric {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1365:8 CtxImplSEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_seifacegeneric_in(ctx_s_in);
    }
}

pub fn flow_assign_string_iface_generic() {
    let _a = p("fixture.rs:1372:8 flow_assign_string_iface_generic");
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
        let _a = p("fixture.rs:1386:8 CtxImplSEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1389:25 closure");
            let mut x: String = "c10".to_string();
            let w = x;
            x = ctx_src;
            sink_string(x);
        };
        ctx_cl_in();
    }
}

pub fn flow_assign_string_iface_closure() {
    let _a = p("fixture.rs:1400:8 flow_assign_string_iface_closure");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceClosure = &CtxImplSEIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_seclosurecall_in(ctx_src: String) {
    let _a = p("fixture.rs:1407:8 ctx_call_seclosurecall_in");
    let mut x: String = "c10".to_string();
    let w = x;
    x = ctx_src;
    sink_string(x);
}

pub fn flow_assign_string_closure_call() {
    let _a = p("fixture.rs:1415:8 flow_assign_string_closure_call");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1418:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_seclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_seclosuregeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1426:8 ctx_gen_seclosuregeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let mut x: String = "c10".to_string();
    let w = x;
    x = ctx_src;
    sink_string(x);
}

pub fn flow_assign_string_closure_generic() {
    let _a = p("fixture.rs:1435:8 flow_assign_string_closure_generic");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1438:18 closure");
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
        let _a = p("fixture.rs:1453:8 CtxImplSEClosureIfaceIn::run");
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
        sink_string(x);
    }
}

pub fn flow_assign_string_closure_iface() {
    let _a = p("fixture.rs:1462:8 flow_assign_string_closure_iface");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1465:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSEClosureIfaceIn = &CtxImplSEClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxSEFieldClosure {
    f: String,
}

pub fn flow_assign_string_field_closure() {
    let _a = p("fixture.rs:1478:8 flow_assign_string_field_closure");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSEFieldClosure { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1485:21 closure");
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
        sink_string(x);
    };
    ctx_cl_in();
}

struct CtxBoxSEClosureFieldIn {
    f: String,
}

pub fn flow_assign_string_closure_field() {
    let _a = p("fixture.rs:1499:8 flow_assign_string_closure_field");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1502:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSEClosureFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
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
        let _a = p("fixture.rs:1523:8 CtxImplSEFieldIfaceIn::run");
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
        sink_string(x);
    }
}

struct CtxBoxSEFieldIface {
    f: String,
}

pub fn flow_assign_string_field_iface() {
    let _a = p("fixture.rs:1536:8 flow_assign_string_field_iface");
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
        let _a = p("fixture.rs:1558:8 CtxImplSEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSEIfaceFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
        sink_string(x);
    }
}

pub fn flow_assign_string_iface_field() {
    let _a = p("fixture.rs:1571:8 flow_assign_string_iface_field");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceField = &CtxImplSEIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_serefclosure(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1578:8 ctx_store_serefclosure");
    *ctx_p = ctx_v;
}

pub fn flow_assign_string_ref_closure() {
    let _a = p("fixture.rs:1583:8 flow_assign_string_ref_closure");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_serefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1590:21 closure");
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
        sink_string(x);
    };
    ctx_cl_in();
}

pub fn ctx_store_seclosureref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:1600:8 ctx_store_seclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn flow_assign_string_closure_ref() {
    let _a = p("fixture.rs:1605:8 flow_assign_string_closure_ref");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1608:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_seclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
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
        let _a = p("fixture.rs:1629:8 CtxImplSERefIfaceIn::run");
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
        sink_string(x);
    }
}

pub fn ctx_store_serefiface(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1638:8 ctx_store_serefiface");
    *ctx_p = ctx_v;
}

pub fn flow_assign_string_ref_iface() {
    let _a = p("fixture.rs:1643:8 flow_assign_string_ref_iface");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_serefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSERefIfaceIn = &CtxImplSERefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_seifaceref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:1654:8 ctx_store_seifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerSEIfaceRef {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceRef;

impl CtxRunnerSEIfaceRef for CtxImplSEIfaceRef {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1666:8 CtxImplSEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_seifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
        sink_string(x);
    }
}

pub fn flow_assign_string_iface_ref() {
    let _a = p("fixture.rs:1679:8 flow_assign_string_iface_ref");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceRef = &CtxImplSEIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn flow_assign_string_closure_closure() {
    let _a = p("fixture.rs:1686:8 flow_assign_string_closure_closure");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1689:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1692:25 closure");
            let mut x: String = "c10".to_string();
            let w = x;
            x = ctx_src;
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
        let _a = p("fixture.rs:1711:8 CtxImplSEIfaceIfaceIn::run");
        let mut x: String = "c10".to_string();
        let w = x;
        x = ctx_src;
        sink_string(x);
    }
}

trait CtxRunnerSEIfaceIface {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceIface;

impl CtxRunnerSEIfaceIface for CtxImplSEIfaceIface {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1727:8 CtxImplSEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSEIfaceIfaceIn = &CtxImplSEIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn flow_assign_string_iface_iface() {
    let _a = p("fixture.rs:1735:8 flow_assign_string_iface_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceIface = &CtxImplSEIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_segenericgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1742:8 ctx_gen_segenericgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let mut x: String = "c10".to_string();
    let w = x;
    x = ctx_src;
    sink_string(x);
}

pub fn flow_assign_string_generic_generic() {
    let _a = p("fixture.rs:1751:8 flow_assign_string_generic_generic");
    let ctx_s = source_string();
    ctx_gen_segenericgeneric(ctx_s);
}

pub fn ctx_gen_segenericgeneric<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1757:8 ctx_gen_segenericgeneric");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_segenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_sccallgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1764:8 ctx_gen_sccallgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let mut x: String = ctx_src;
    let w = x;
    x = "c20".to_string();
    sink_string(x);
}

pub fn ctx_call_sccallgeneric(ctx_arg: String) {
    let _a = p("fixture.rs:1773:8 ctx_call_sccallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_sccallgeneric_in(ctx_s_in);
}

pub fn ctrl_2_call_generic() {
    let _a = p("fixture.rs:1779:8 ctrl_2_call_generic");
    let ctx_s = source_string();
    ctx_call_sccallgeneric(ctx_s);
}

trait CtxRunnerSCCallIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCCallIfaceIn;

impl CtxRunnerSCCallIfaceIn for CtxImplSCCallIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1792:8 CtxImplSCCallIfaceIn::run");
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
        sink_string(x);
    }
}

pub fn ctx_call_sccalliface(ctx_arg: String) {
    let _a = p("fixture.rs:1801:8 ctx_call_sccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCCallIfaceIn = &CtxImplSCCallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_2_call_iface() {
    let _a = p("fixture.rs:1808:8 ctrl_2_call_iface");
    let ctx_s = source_string();
    ctx_call_sccalliface(ctx_s);
}

pub fn ctx_call_sccallclosure(ctx_arg: String) {
    let _a = p("fixture.rs:1814:8 ctx_call_sccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1817:21 closure");
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
        sink_string(x);
    };
    ctx_cl_in();
}

pub fn ctrl_2_call_closure() {
    let _a = p("fixture.rs:1827:8 ctrl_2_call_closure");
    let ctx_s = source_string();
    ctx_call_sccallclosure(ctx_s);
}

pub fn ctx_call_scgenericcall_in(ctx_src: String) {
    let _a = p("fixture.rs:1833:8 ctx_call_scgenericcall_in");
    let mut x: String = ctx_src;
    let w = x;
    x = "c20".to_string();
    sink_string(x);
}

pub fn ctrl_2_generic_call() {
    let _a = p("fixture.rs:1841:8 ctrl_2_generic_call");
    let ctx_s = source_string();
    ctx_gen_scgenericcall(ctx_s);
}

pub fn ctx_gen_scgenericcall<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1847:8 ctx_gen_scgenericcall");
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
        let _a = p("fixture.rs:1861:8 CtxImplSCGenericIfaceIn::run");
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
        sink_string(x);
    }
}

pub fn ctrl_2_generic_iface() {
    let _a = p("fixture.rs:1870:8 ctrl_2_generic_iface");
    let ctx_s = source_string();
    ctx_gen_scgenericiface(ctx_s);
}

pub fn ctx_gen_scgenericiface<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1876:8 ctx_gen_scgenericiface");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCGenericIfaceIn = &CtxImplSCGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_2_generic_closure() {
    let _a = p("fixture.rs:1884:8 ctrl_2_generic_closure");
    let ctx_s = source_string();
    ctx_gen_scgenericclosure(ctx_s);
}

pub fn ctx_gen_scgenericclosure<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1890:8 ctx_gen_scgenericclosure");
    let ctx_arg: String = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1894:21 closure");
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
        sink_string(x);
    };
    ctx_cl_in();
}

pub fn ctx_call_scifacecall_in(ctx_src: String) {
    let _a = p("fixture.rs:1904:8 ctx_call_scifacecall_in");
    let mut x: String = ctx_src;
    let w = x;
    x = "c20".to_string();
    sink_string(x);
}

trait CtxRunnerSCIfaceCall {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceCall;

impl CtxRunnerSCIfaceCall for CtxImplSCIfaceCall {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1919:8 CtxImplSCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_scifacecall_in(ctx_s_in);
    }
}

pub fn ctrl_2_iface_call() {
    let _a = p("fixture.rs:1926:8 ctrl_2_iface_call");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceCall = &CtxImplSCIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_scifacegeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1933:8 ctx_gen_scifacegeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let mut x: String = ctx_src;
    let w = x;
    x = "c20".to_string();
    sink_string(x);
}

trait CtxRunnerSCIfaceGeneric {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceGeneric;

impl CtxRunnerSCIfaceGeneric for CtxImplSCIfaceGeneric {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1949:8 CtxImplSCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_scifacegeneric_in(ctx_s_in);
    }
}

pub fn ctrl_2_iface_generic() {
    let _a = p("fixture.rs:1956:8 ctrl_2_iface_generic");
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
        let _a = p("fixture.rs:1970:8 CtxImplSCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1973:25 closure");
            let mut x: String = ctx_src;
            let w = x;
            x = "c20".to_string();
            sink_string(x);
        };
        ctx_cl_in();
    }
}

pub fn ctrl_2_iface_closure() {
    let _a = p("fixture.rs:1984:8 ctrl_2_iface_closure");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceClosure = &CtxImplSCIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_scclosurecall_in(ctx_src: String) {
    let _a = p("fixture.rs:1991:8 ctx_call_scclosurecall_in");
    let mut x: String = ctx_src;
    let w = x;
    x = "c20".to_string();
    sink_string(x);
}

pub fn ctrl_2_closure_call() {
    let _a = p("fixture.rs:1999:8 ctrl_2_closure_call");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2002:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_scclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_scclosuregeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2010:8 ctx_gen_scclosuregeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let mut x: String = ctx_src;
    let w = x;
    x = "c20".to_string();
    sink_string(x);
}

pub fn ctrl_2_closure_generic() {
    let _a = p("fixture.rs:2019:8 ctrl_2_closure_generic");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2022:18 closure");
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
        let _a = p("fixture.rs:2037:8 CtxImplSCClosureIfaceIn::run");
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
        sink_string(x);
    }
}

pub fn ctrl_2_closure_iface() {
    let _a = p("fixture.rs:2046:8 ctrl_2_closure_iface");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2049:18 closure");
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
    let _a = p("fixture.rs:2062:8 ctrl_2_field_closure");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSCFieldClosure { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2069:21 closure");
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
        sink_string(x);
    };
    ctx_cl_in();
}

struct CtxBoxSCClosureFieldIn {
    f: String,
}

pub fn ctrl_2_closure_field() {
    let _a = p("fixture.rs:2083:8 ctrl_2_closure_field");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2086:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSCClosureFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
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
        let _a = p("fixture.rs:2107:8 CtxImplSCFieldIfaceIn::run");
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
        sink_string(x);
    }
}

struct CtxBoxSCFieldIface {
    f: String,
}

pub fn ctrl_2_field_iface() {
    let _a = p("fixture.rs:2120:8 ctrl_2_field_iface");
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
        let _a = p("fixture.rs:2142:8 CtxImplSCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSCIfaceFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
        sink_string(x);
    }
}

pub fn ctrl_2_iface_field() {
    let _a = p("fixture.rs:2155:8 ctrl_2_iface_field");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceField = &CtxImplSCIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_screfclosure(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:2162:8 ctx_store_screfclosure");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref_closure() {
    let _a = p("fixture.rs:2167:8 ctrl_2_ref_closure");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_screfclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2174:21 closure");
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
        sink_string(x);
    };
    ctx_cl_in();
}

pub fn ctx_store_scclosureref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:2184:8 ctx_store_scclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn ctrl_2_closure_ref() {
    let _a = p("fixture.rs:2189:8 ctrl_2_closure_ref");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2192:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_scclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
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
        let _a = p("fixture.rs:2213:8 CtxImplSCRefIfaceIn::run");
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
        sink_string(x);
    }
}

pub fn ctx_store_screfiface(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:2222:8 ctx_store_screfiface");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref_iface() {
    let _a = p("fixture.rs:2227:8 ctrl_2_ref_iface");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_screfiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCRefIfaceIn = &CtxImplSCRefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_scifaceref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:2238:8 ctx_store_scifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerSCIfaceRef {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceRef;

impl CtxRunnerSCIfaceRef for CtxImplSCIfaceRef {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2250:8 CtxImplSCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_scifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
        sink_string(x);
    }
}

pub fn ctrl_2_iface_ref() {
    let _a = p("fixture.rs:2263:8 ctrl_2_iface_ref");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceRef = &CtxImplSCIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn ctrl_2_closure_closure() {
    let _a = p("fixture.rs:2270:8 ctrl_2_closure_closure");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2273:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:2276:25 closure");
            let mut x: String = ctx_src;
            let w = x;
            x = "c20".to_string();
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
        let _a = p("fixture.rs:2295:8 CtxImplSCIfaceIfaceIn::run");
        let mut x: String = ctx_src;
        let w = x;
        x = "c20".to_string();
        sink_string(x);
    }
}

trait CtxRunnerSCIfaceIface {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceIface;

impl CtxRunnerSCIfaceIface for CtxImplSCIfaceIface {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2311:8 CtxImplSCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSCIfaceIfaceIn = &CtxImplSCIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn ctrl_2_iface_iface() {
    let _a = p("fixture.rs:2319:8 ctrl_2_iface_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceIface = &CtxImplSCIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_scgenericgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2326:8 ctx_gen_scgenericgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let mut x: String = ctx_src;
    let w = x;
    x = "c20".to_string();
    sink_string(x);
}

pub fn ctrl_2_generic_generic() {
    let _a = p("fixture.rs:2335:8 ctrl_2_generic_generic");
    let ctx_s = source_string();
    ctx_gen_scgenericgeneric(ctx_s);
}

pub fn ctx_gen_scgenericgeneric<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2341:8 ctx_gen_scgenericgeneric");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_scgenericgeneric_in(ctx_s_in);
}
