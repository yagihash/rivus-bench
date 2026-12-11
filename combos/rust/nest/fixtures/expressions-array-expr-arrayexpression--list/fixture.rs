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
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctx_call_ecallgeneric(ctx_arg: i64) {
    let _a = p("fixture.rs:25:8 ctx_call_ecallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_ecallgeneric_in(ctx_s_in);
}

pub fn flow_first_call_generic() {
    let _a = p("fixture.rs:31:8 flow_first_call_generic");
    let ctx_s = source();
    ctx_call_ecallgeneric(ctx_s);
}

trait CtxRunnerECallIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplECallIfaceIn;

impl CtxRunnerECallIfaceIn for CtxImplECallIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:44:8 CtxImplECallIfaceIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

pub fn ctx_call_ecalliface(ctx_arg: i64) {
    let _a = p("fixture.rs:57:8 ctx_call_ecalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerECallIfaceIn = &CtxImplECallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_first_call_iface() {
    let _a = p("fixture.rs:64:8 flow_first_call_iface");
    let ctx_s = source();
    ctx_call_ecalliface(ctx_s);
}

pub fn ctx_call_ecallclosure(ctx_arg: i64) {
    let _a = p("fixture.rs:70:8 ctx_call_ecallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:73:21 closure");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    };
    ctx_cl_in();
}

pub fn flow_first_call_closure() {
    let _a = p("fixture.rs:87:8 flow_first_call_closure");
    let ctx_s = source();
    ctx_call_ecallclosure(ctx_s);
}

pub fn ctx_call_egenericcall_in(ctx_src: i64) {
    let _a = p("fixture.rs:93:8 ctx_call_egenericcall_in");
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn flow_first_generic_call() {
    let _a = p("fixture.rs:105:8 flow_first_generic_call");
    let ctx_s = source();
    ctx_gen_egenericcall(ctx_s);
}

pub fn ctx_gen_egenericcall<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:111:8 ctx_gen_egenericcall");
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
        let _a = p("fixture.rs:125:8 CtxImplEGenericIfaceIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

pub fn flow_first_generic_iface() {
    let _a = p("fixture.rs:138:8 flow_first_generic_iface");
    let ctx_s = source();
    ctx_gen_egenericiface(ctx_s);
}

pub fn ctx_gen_egenericiface<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:144:8 ctx_gen_egenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerEGenericIfaceIn = &CtxImplEGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_first_generic_closure() {
    let _a = p("fixture.rs:152:8 flow_first_generic_closure");
    let ctx_s = source();
    ctx_gen_egenericclosure(ctx_s);
}

pub fn ctx_gen_egenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:158:8 ctx_gen_egenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:162:21 closure");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctx_call_eifacecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:176:8 ctx_call_eifacecall_in");
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

trait CtxRunnerEIfaceCall {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceCall;

impl CtxRunnerEIfaceCall for CtxImplEIfaceCall {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:195:8 CtxImplEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_eifacecall_in(ctx_s_in);
    }
}

pub fn flow_first_iface_call() {
    let _a = p("fixture.rs:202:8 flow_first_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceCall = &CtxImplEIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_eifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:209:8 ctx_gen_eifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

trait CtxRunnerEIfaceGeneric {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceGeneric;

impl CtxRunnerEIfaceGeneric for CtxImplEIfaceGeneric {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:229:8 CtxImplEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_eifacegeneric_in(ctx_s_in);
    }
}

pub fn flow_first_iface_generic() {
    let _a = p("fixture.rs:236:8 flow_first_iface_generic");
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
        let _a = p("fixture.rs:250:8 CtxImplEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:253:25 closure");
            let _k = 30;
            let x = ctx_src;
            let y = 20;
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
            sink(r);
        };
        ctx_cl_in();
    }
}

pub fn flow_first_iface_closure() {
    let _a = p("fixture.rs:268:8 flow_first_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceClosure = &CtxImplEIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_eclosurecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:275:8 ctx_call_eclosurecall_in");
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn flow_first_closure_call() {
    let _a = p("fixture.rs:287:8 flow_first_closure_call");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:290:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_eclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_eclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:298:8 ctx_gen_eclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn flow_first_closure_generic() {
    let _a = p("fixture.rs:311:8 flow_first_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:314:18 closure");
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
        let _a = p("fixture.rs:329:8 CtxImplEClosureIfaceIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

pub fn flow_first_closure_iface() {
    let _a = p("fixture.rs:342:8 flow_first_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:345:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEClosureIfaceIn = &CtxImplEClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxEFieldClosure {
    f: i64,
}

pub fn flow_first_field_closure() {
    let _a = p("fixture.rs:358:8 flow_first_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxEFieldClosure { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:365:21 closure");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    };
    ctx_cl_in();
}

struct CtxBoxEClosureFieldIn {
    f: i64,
}

pub fn flow_first_closure_field() {
    let _a = p("fixture.rs:383:8 flow_first_closure_field");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:386:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEClosureFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:411:8 CtxImplEFieldIfaceIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

struct CtxBoxEFieldIface {
    f: i64,
}

pub fn flow_first_field_iface() {
    let _a = p("fixture.rs:428:8 flow_first_field_iface");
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
        let _a = p("fixture.rs:450:8 CtxImplEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEIfaceFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

pub fn flow_first_iface_field() {
    let _a = p("fixture.rs:467:8 flow_first_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceField = &CtxImplEIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_erefclosure(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:474:8 ctx_store_erefclosure");
    *ctx_p = ctx_v;
}

pub fn flow_first_ref_closure() {
    let _a = p("fixture.rs:479:8 flow_first_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_erefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:486:21 closure");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctx_store_eclosureref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:500:8 ctx_store_eclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn flow_first_closure_ref() {
    let _a = p("fixture.rs:505:8 flow_first_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:508:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_eclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:533:8 CtxImplERefIfaceIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

pub fn ctx_store_erefiface(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:546:8 ctx_store_erefiface");
    *ctx_p = ctx_v;
}

pub fn flow_first_ref_iface() {
    let _a = p("fixture.rs:551:8 flow_first_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_erefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerERefIfaceIn = &CtxImplERefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_eifaceref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:562:8 ctx_store_eifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerEIfaceRef {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceRef;

impl CtxRunnerEIfaceRef for CtxImplEIfaceRef {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:574:8 CtxImplEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_eifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

pub fn flow_first_iface_ref() {
    let _a = p("fixture.rs:591:8 flow_first_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceRef = &CtxImplEIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn flow_first_closure_closure() {
    let _a = p("fixture.rs:598:8 flow_first_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:601:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:604:25 closure");
            let _k = 30;
            let x = ctx_src;
            let y = 20;
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:627:8 CtxImplEIfaceIfaceIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

trait CtxRunnerEIfaceIface {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplEIfaceIface;

impl CtxRunnerEIfaceIface for CtxImplEIfaceIface {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:647:8 CtxImplEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEIfaceIfaceIn = &CtxImplEIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn flow_first_iface_iface() {
    let _a = p("fixture.rs:655:8 flow_first_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceIface = &CtxImplEIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_egenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:662:8 ctx_gen_egenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn flow_first_generic_generic() {
    let _a = p("fixture.rs:675:8 flow_first_generic_generic");
    let ctx_s = source();
    ctx_gen_egenericgeneric(ctx_s);
}

pub fn ctx_gen_egenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:681:8 ctx_gen_egenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_egenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_ccallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:688:8 ctx_gen_ccallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctx_call_ccallgeneric(ctx_arg: i64) {
    let _a = p("fixture.rs:701:8 ctx_call_ccallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_ccallgeneric_in(ctx_s_in);
}

pub fn ctrl_1_call_generic() {
    let _a = p("fixture.rs:707:8 ctrl_1_call_generic");
    let ctx_s = source();
    ctx_call_ccallgeneric(ctx_s);
}

trait CtxRunnerCCallIfaceIn {
    fn run(&self, ctx_src: i64);
}

struct CtxImplCCallIfaceIn;

impl CtxRunnerCCallIfaceIn for CtxImplCCallIfaceIn {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:720:8 CtxImplCCallIfaceIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

pub fn ctx_call_ccalliface(ctx_arg: i64) {
    let _a = p("fixture.rs:733:8 ctx_call_ccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCCallIfaceIn = &CtxImplCCallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_1_call_iface() {
    let _a = p("fixture.rs:740:8 ctrl_1_call_iface");
    let ctx_s = source();
    ctx_call_ccalliface(ctx_s);
}

pub fn ctx_call_ccallclosure(ctx_arg: i64) {
    let _a = p("fixture.rs:746:8 ctx_call_ccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:749:21 closure");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctrl_1_call_closure() {
    let _a = p("fixture.rs:763:8 ctrl_1_call_closure");
    let ctx_s = source();
    ctx_call_ccallclosure(ctx_s);
}

pub fn ctx_call_cgenericcall_in(ctx_src: i64) {
    let _a = p("fixture.rs:769:8 ctx_call_cgenericcall_in");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctrl_1_generic_call() {
    let _a = p("fixture.rs:781:8 ctrl_1_generic_call");
    let ctx_s = source();
    ctx_gen_cgenericcall(ctx_s);
}

pub fn ctx_gen_cgenericcall<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:787:8 ctx_gen_cgenericcall");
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
        let _a = p("fixture.rs:801:8 CtxImplCGenericIfaceIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

pub fn ctrl_1_generic_iface() {
    let _a = p("fixture.rs:814:8 ctrl_1_generic_iface");
    let ctx_s = source();
    ctx_gen_cgenericiface(ctx_s);
}

pub fn ctx_gen_cgenericiface<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:820:8 ctx_gen_cgenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCGenericIfaceIn = &CtxImplCGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_1_generic_closure() {
    let _a = p("fixture.rs:828:8 ctrl_1_generic_closure");
    let ctx_s = source();
    ctx_gen_cgenericclosure(ctx_s);
}

pub fn ctx_gen_cgenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:834:8 ctx_gen_cgenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:838:21 closure");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctx_call_cifacecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:852:8 ctx_call_cifacecall_in");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

trait CtxRunnerCIfaceCall {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceCall;

impl CtxRunnerCIfaceCall for CtxImplCIfaceCall {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:871:8 CtxImplCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_cifacecall_in(ctx_s_in);
    }
}

pub fn ctrl_1_iface_call() {
    let _a = p("fixture.rs:878:8 ctrl_1_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceCall = &CtxImplCIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_cifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:885:8 ctx_gen_cifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

trait CtxRunnerCIfaceGeneric {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceGeneric;

impl CtxRunnerCIfaceGeneric for CtxImplCIfaceGeneric {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:905:8 CtxImplCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_cifacegeneric_in(ctx_s_in);
    }
}

pub fn ctrl_1_iface_generic() {
    let _a = p("fixture.rs:912:8 ctrl_1_iface_generic");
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
        let _a = p("fixture.rs:926:8 CtxImplCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:929:25 closure");
            let _k = ctx_src;
            let x = 10;
            let y = 20;
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
            sink(r);
        };
        ctx_cl_in();
    }
}

pub fn ctrl_1_iface_closure() {
    let _a = p("fixture.rs:944:8 ctrl_1_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceClosure = &CtxImplCIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_cclosurecall_in(ctx_src: i64) {
    let _a = p("fixture.rs:951:8 ctx_call_cclosurecall_in");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctrl_1_closure_call() {
    let _a = p("fixture.rs:963:8 ctrl_1_closure_call");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:966:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_cclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_cclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:974:8 ctx_gen_cclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctrl_1_closure_generic() {
    let _a = p("fixture.rs:987:8 ctrl_1_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:990:18 closure");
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
        let _a = p("fixture.rs:1005:8 CtxImplCClosureIfaceIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

pub fn ctrl_1_closure_iface() {
    let _a = p("fixture.rs:1018:8 ctrl_1_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1021:18 closure");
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
    let _a = p("fixture.rs:1034:8 ctrl_1_field_closure");
    let ctx_s = source();
    let mut ctx_b = CtxBoxCFieldClosure { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1041:21 closure");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    };
    ctx_cl_in();
}

struct CtxBoxCClosureFieldIn {
    f: i64,
}

pub fn ctrl_1_closure_field() {
    let _a = p("fixture.rs:1059:8 ctrl_1_closure_field");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1062:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCClosureFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:1087:8 CtxImplCFieldIfaceIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

struct CtxBoxCFieldIface {
    f: i64,
}

pub fn ctrl_1_field_iface() {
    let _a = p("fixture.rs:1104:8 ctrl_1_field_iface");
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
        let _a = p("fixture.rs:1126:8 CtxImplCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCIfaceFieldIn { f: 0 };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

pub fn ctrl_1_iface_field() {
    let _a = p("fixture.rs:1143:8 ctrl_1_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceField = &CtxImplCIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_crefclosure(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:1150:8 ctx_store_crefclosure");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref_closure() {
    let _a = p("fixture.rs:1155:8 ctrl_1_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_crefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1162:21 closure");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    };
    ctx_cl_in();
}

pub fn ctx_store_cclosureref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:1176:8 ctx_store_cclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn ctrl_1_closure_ref() {
    let _a = p("fixture.rs:1181:8 ctrl_1_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1184:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_cclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:1209:8 CtxImplCRefIfaceIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

pub fn ctx_store_crefiface(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:1222:8 ctx_store_crefiface");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref_iface() {
    let _a = p("fixture.rs:1227:8 ctrl_1_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_crefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCRefIfaceIn = &CtxImplCRefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_cifaceref_in(ctx_p_in: &mut i64, ctx_v_in: i64) {
    let _a = p("fixture.rs:1238:8 ctx_store_cifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerCIfaceRef {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceRef;

impl CtxRunnerCIfaceRef for CtxImplCIfaceRef {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1250:8 CtxImplCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_store_cifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

pub fn ctrl_1_iface_ref() {
    let _a = p("fixture.rs:1267:8 ctrl_1_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceRef = &CtxImplCIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn ctrl_1_closure_closure() {
    let _a = p("fixture.rs:1274:8 ctrl_1_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:1277:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1280:25 closure");
            let _k = ctx_src;
            let x = 10;
            let y = 20;
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:1303:8 CtxImplCIfaceIfaceIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink(r);
    }
}

trait CtxRunnerCIfaceIface {
    fn run(&self, ctx_arg: i64);
}

struct CtxImplCIfaceIface;

impl CtxRunnerCIfaceIface for CtxImplCIfaceIface {
    fn run(&self, ctx_arg: i64) {
        let _a = p("fixture.rs:1323:8 CtxImplCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCIfaceIfaceIn = &CtxImplCIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn ctrl_1_iface_iface() {
    let _a = p("fixture.rs:1331:8 ctrl_1_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceIface = &CtxImplCIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_cgenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1338:8 ctx_gen_cgenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink(r);
}

pub fn ctrl_1_generic_generic() {
    let _a = p("fixture.rs:1351:8 ctrl_1_generic_generic");
    let ctx_s = source();
    ctx_gen_cgenericgeneric(ctx_s);
}

pub fn ctx_gen_cgenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1357:8 ctx_gen_cgenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_cgenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_secallgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1364:8 ctx_gen_secallgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let _k = "c30".to_string();
    let x = ctx_src;
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn ctx_call_secallgeneric(ctx_arg: String) {
    let _a = p("fixture.rs:1377:8 ctx_call_secallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_secallgeneric_in(ctx_s_in);
}

pub fn flow_first_string_call_generic() {
    let _a = p("fixture.rs:1383:8 flow_first_string_call_generic");
    let ctx_s = source_string();
    ctx_call_secallgeneric(ctx_s);
}

trait CtxRunnerSECallIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSECallIfaceIn;

impl CtxRunnerSECallIfaceIn for CtxImplSECallIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1396:8 CtxImplSECallIfaceIn::run");
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

pub fn ctx_call_secalliface(ctx_arg: String) {
    let _a = p("fixture.rs:1409:8 ctx_call_secalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSECallIfaceIn = &CtxImplSECallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_first_string_call_iface() {
    let _a = p("fixture.rs:1416:8 flow_first_string_call_iface");
    let ctx_s = source_string();
    ctx_call_secalliface(ctx_s);
}

pub fn ctx_call_secallclosure(ctx_arg: String) {
    let _a = p("fixture.rs:1422:8 ctx_call_secallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1425:21 closure");
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    };
    ctx_cl_in();
}

pub fn flow_first_string_call_closure() {
    let _a = p("fixture.rs:1439:8 flow_first_string_call_closure");
    let ctx_s = source_string();
    ctx_call_secallclosure(ctx_s);
}

pub fn ctx_call_segenericcall_in(ctx_src: String) {
    let _a = p("fixture.rs:1445:8 ctx_call_segenericcall_in");
    let _k = "c30".to_string();
    let x = ctx_src;
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn flow_first_string_generic_call() {
    let _a = p("fixture.rs:1457:8 flow_first_string_generic_call");
    let ctx_s = source_string();
    ctx_gen_segenericcall(ctx_s);
}

pub fn ctx_gen_segenericcall<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1463:8 ctx_gen_segenericcall");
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
        let _a = p("fixture.rs:1477:8 CtxImplSEGenericIfaceIn::run");
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

pub fn flow_first_string_generic_iface() {
    let _a = p("fixture.rs:1490:8 flow_first_string_generic_iface");
    let ctx_s = source_string();
    ctx_gen_segenericiface(ctx_s);
}

pub fn ctx_gen_segenericiface<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1496:8 ctx_gen_segenericiface");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSEGenericIfaceIn = &CtxImplSEGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn flow_first_string_generic_closure() {
    let _a = p("fixture.rs:1504:8 flow_first_string_generic_closure");
    let ctx_s = source_string();
    ctx_gen_segenericclosure(ctx_s);
}

pub fn ctx_gen_segenericclosure<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1510:8 ctx_gen_segenericclosure");
    let ctx_arg: String = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1514:21 closure");
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    };
    ctx_cl_in();
}

pub fn ctx_call_seifacecall_in(ctx_src: String) {
    let _a = p("fixture.rs:1528:8 ctx_call_seifacecall_in");
    let _k = "c30".to_string();
    let x = ctx_src;
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

trait CtxRunnerSEIfaceCall {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceCall;

impl CtxRunnerSEIfaceCall for CtxImplSEIfaceCall {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1547:8 CtxImplSEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_seifacecall_in(ctx_s_in);
    }
}

pub fn flow_first_string_iface_call() {
    let _a = p("fixture.rs:1554:8 flow_first_string_iface_call");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceCall = &CtxImplSEIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_seifacegeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1561:8 ctx_gen_seifacegeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let _k = "c30".to_string();
    let x = ctx_src;
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

trait CtxRunnerSEIfaceGeneric {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceGeneric;

impl CtxRunnerSEIfaceGeneric for CtxImplSEIfaceGeneric {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1581:8 CtxImplSEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_seifacegeneric_in(ctx_s_in);
    }
}

pub fn flow_first_string_iface_generic() {
    let _a = p("fixture.rs:1588:8 flow_first_string_iface_generic");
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
        let _a = p("fixture.rs:1602:8 CtxImplSEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1605:25 closure");
            let _k = "c30".to_string();
            let x = ctx_src;
            let y = "c20".to_string();
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
            sink_string(r);
        };
        ctx_cl_in();
    }
}

pub fn flow_first_string_iface_closure() {
    let _a = p("fixture.rs:1620:8 flow_first_string_iface_closure");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceClosure = &CtxImplSEIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_seclosurecall_in(ctx_src: String) {
    let _a = p("fixture.rs:1627:8 ctx_call_seclosurecall_in");
    let _k = "c30".to_string();
    let x = ctx_src;
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn flow_first_string_closure_call() {
    let _a = p("fixture.rs:1639:8 flow_first_string_closure_call");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1642:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_seclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_seclosuregeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:1650:8 ctx_gen_seclosuregeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let _k = "c30".to_string();
    let x = ctx_src;
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn flow_first_string_closure_generic() {
    let _a = p("fixture.rs:1663:8 flow_first_string_closure_generic");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1666:18 closure");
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
        let _a = p("fixture.rs:1681:8 CtxImplSEClosureIfaceIn::run");
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

pub fn flow_first_string_closure_iface() {
    let _a = p("fixture.rs:1694:8 flow_first_string_closure_iface");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1697:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSEClosureIfaceIn = &CtxImplSEClosureIfaceIn;
        ctx_r_in.run(ctx_s_in);
    };
    ctx_cl();
}

struct CtxBoxSEFieldClosure {
    f: String,
}

pub fn flow_first_string_field_closure() {
    let _a = p("fixture.rs:1710:8 flow_first_string_field_closure");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSEFieldClosure { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1717:21 closure");
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    };
    ctx_cl_in();
}

struct CtxBoxSEClosureFieldIn {
    f: String,
}

pub fn flow_first_string_closure_field() {
    let _a = p("fixture.rs:1735:8 flow_first_string_closure_field");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1738:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSEClosureFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:1763:8 CtxImplSEFieldIfaceIn::run");
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

struct CtxBoxSEFieldIface {
    f: String,
}

pub fn flow_first_string_field_iface() {
    let _a = p("fixture.rs:1780:8 flow_first_string_field_iface");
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
        let _a = p("fixture.rs:1802:8 CtxImplSEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSEIfaceFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

pub fn flow_first_string_iface_field() {
    let _a = p("fixture.rs:1819:8 flow_first_string_iface_field");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceField = &CtxImplSEIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_serefclosure(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1826:8 ctx_store_serefclosure");
    *ctx_p = ctx_v;
}

pub fn flow_first_string_ref_closure() {
    let _a = p("fixture.rs:1831:8 flow_first_string_ref_closure");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_serefclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:1838:21 closure");
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    };
    ctx_cl_in();
}

pub fn ctx_store_seclosureref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:1852:8 ctx_store_seclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn flow_first_string_closure_ref() {
    let _a = p("fixture.rs:1857:8 flow_first_string_closure_ref");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1860:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_seclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:1885:8 CtxImplSERefIfaceIn::run");
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

pub fn ctx_store_serefiface(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1898:8 ctx_store_serefiface");
    *ctx_p = ctx_v;
}

pub fn flow_first_string_ref_iface() {
    let _a = p("fixture.rs:1903:8 flow_first_string_ref_iface");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_serefiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSERefIfaceIn = &CtxImplSERefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_seifaceref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:1914:8 ctx_store_seifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerSEIfaceRef {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceRef;

impl CtxRunnerSEIfaceRef for CtxImplSEIfaceRef {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1926:8 CtxImplSEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_seifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

pub fn flow_first_string_iface_ref() {
    let _a = p("fixture.rs:1943:8 flow_first_string_iface_ref");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceRef = &CtxImplSEIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn flow_first_string_closure_closure() {
    let _a = p("fixture.rs:1950:8 flow_first_string_closure_closure");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1953:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:1956:25 closure");
            let _k = "c30".to_string();
            let x = ctx_src;
            let y = "c20".to_string();
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:1979:8 CtxImplSEIfaceIfaceIn::run");
        let _k = "c30".to_string();
        let x = ctx_src;
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

trait CtxRunnerSEIfaceIface {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSEIfaceIface;

impl CtxRunnerSEIfaceIface for CtxImplSEIfaceIface {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:1999:8 CtxImplSEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSEIfaceIfaceIn = &CtxImplSEIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn flow_first_string_iface_iface() {
    let _a = p("fixture.rs:2007:8 flow_first_string_iface_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSEIfaceIface = &CtxImplSEIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_segenericgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2014:8 ctx_gen_segenericgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let _k = "c30".to_string();
    let x = ctx_src;
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn flow_first_string_generic_generic() {
    let _a = p("fixture.rs:2027:8 flow_first_string_generic_generic");
    let ctx_s = source_string();
    ctx_gen_segenericgeneric(ctx_s);
}

pub fn ctx_gen_segenericgeneric<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2033:8 ctx_gen_segenericgeneric");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_segenericgeneric_in(ctx_s_in);
}

pub fn ctx_gen_sccallgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2040:8 ctx_gen_sccallgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let _k = ctx_src;
    let x = "c10".to_string();
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn ctx_call_sccallgeneric(ctx_arg: String) {
    let _a = p("fixture.rs:2053:8 ctx_call_sccallgeneric");
    let ctx_s_in = ctx_arg;
    ctx_gen_sccallgeneric_in(ctx_s_in);
}

pub fn ctrl_2_call_generic() {
    let _a = p("fixture.rs:2059:8 ctrl_2_call_generic");
    let ctx_s = source_string();
    ctx_call_sccallgeneric(ctx_s);
}

trait CtxRunnerSCCallIfaceIn {
    fn run(&self, ctx_src: String);
}

struct CtxImplSCCallIfaceIn;

impl CtxRunnerSCCallIfaceIn for CtxImplSCCallIfaceIn {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2072:8 CtxImplSCCallIfaceIn::run");
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

pub fn ctx_call_sccalliface(ctx_arg: String) {
    let _a = p("fixture.rs:2085:8 ctx_call_sccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCCallIfaceIn = &CtxImplSCCallIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_2_call_iface() {
    let _a = p("fixture.rs:2092:8 ctrl_2_call_iface");
    let ctx_s = source_string();
    ctx_call_sccalliface(ctx_s);
}

pub fn ctx_call_sccallclosure(ctx_arg: String) {
    let _a = p("fixture.rs:2098:8 ctx_call_sccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2101:21 closure");
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    };
    ctx_cl_in();
}

pub fn ctrl_2_call_closure() {
    let _a = p("fixture.rs:2115:8 ctrl_2_call_closure");
    let ctx_s = source_string();
    ctx_call_sccallclosure(ctx_s);
}

pub fn ctx_call_scgenericcall_in(ctx_src: String) {
    let _a = p("fixture.rs:2121:8 ctx_call_scgenericcall_in");
    let _k = ctx_src;
    let x = "c10".to_string();
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn ctrl_2_generic_call() {
    let _a = p("fixture.rs:2133:8 ctrl_2_generic_call");
    let ctx_s = source_string();
    ctx_gen_scgenericcall(ctx_s);
}

pub fn ctx_gen_scgenericcall<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2139:8 ctx_gen_scgenericcall");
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
        let _a = p("fixture.rs:2153:8 CtxImplSCGenericIfaceIn::run");
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

pub fn ctrl_2_generic_iface() {
    let _a = p("fixture.rs:2166:8 ctrl_2_generic_iface");
    let ctx_s = source_string();
    ctx_gen_scgenericiface(ctx_s);
}

pub fn ctx_gen_scgenericiface<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2172:8 ctx_gen_scgenericiface");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCGenericIfaceIn = &CtxImplSCGenericIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctrl_2_generic_closure() {
    let _a = p("fixture.rs:2180:8 ctrl_2_generic_closure");
    let ctx_s = source_string();
    ctx_gen_scgenericclosure(ctx_s);
}

pub fn ctx_gen_scgenericclosure<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2186:8 ctx_gen_scgenericclosure");
    let ctx_arg: String = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2190:21 closure");
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    };
    ctx_cl_in();
}

pub fn ctx_call_scifacecall_in(ctx_src: String) {
    let _a = p("fixture.rs:2204:8 ctx_call_scifacecall_in");
    let _k = ctx_src;
    let x = "c10".to_string();
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

trait CtxRunnerSCIfaceCall {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceCall;

impl CtxRunnerSCIfaceCall for CtxImplSCIfaceCall {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2223:8 CtxImplSCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        ctx_call_scifacecall_in(ctx_s_in);
    }
}

pub fn ctrl_2_iface_call() {
    let _a = p("fixture.rs:2230:8 ctrl_2_iface_call");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceCall = &CtxImplSCIfaceCall;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_scifacegeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2237:8 ctx_gen_scifacegeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let _k = ctx_src;
    let x = "c10".to_string();
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

trait CtxRunnerSCIfaceGeneric {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceGeneric;

impl CtxRunnerSCIfaceGeneric for CtxImplSCIfaceGeneric {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2257:8 CtxImplSCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        ctx_gen_scifacegeneric_in(ctx_s_in);
    }
}

pub fn ctrl_2_iface_generic() {
    let _a = p("fixture.rs:2264:8 ctrl_2_iface_generic");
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
        let _a = p("fixture.rs:2278:8 CtxImplSCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:2281:25 closure");
            let _k = ctx_src;
            let x = "c10".to_string();
            let y = "c20".to_string();
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
            sink_string(r);
        };
        ctx_cl_in();
    }
}

pub fn ctrl_2_iface_closure() {
    let _a = p("fixture.rs:2296:8 ctrl_2_iface_closure");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceClosure = &CtxImplSCIfaceClosure;
    ctx_r.run(ctx_s);
}

pub fn ctx_call_scclosurecall_in(ctx_src: String) {
    let _a = p("fixture.rs:2303:8 ctx_call_scclosurecall_in");
    let _k = ctx_src;
    let x = "c10".to_string();
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn ctrl_2_closure_call() {
    let _a = p("fixture.rs:2315:8 ctrl_2_closure_call");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2318:18 closure");
        let ctx_s_in = ctx_arg;
        ctx_call_scclosurecall_in(ctx_s_in);
    };
    ctx_cl();
}

pub fn ctx_gen_scclosuregeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2326:8 ctx_gen_scclosuregeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let _k = ctx_src;
    let x = "c10".to_string();
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn ctrl_2_closure_generic() {
    let _a = p("fixture.rs:2339:8 ctrl_2_closure_generic");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2342:18 closure");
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
        let _a = p("fixture.rs:2357:8 CtxImplSCClosureIfaceIn::run");
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

pub fn ctrl_2_closure_iface() {
    let _a = p("fixture.rs:2370:8 ctrl_2_closure_iface");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2373:18 closure");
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
    let _a = p("fixture.rs:2386:8 ctrl_2_field_closure");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSCFieldClosure { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_arg = ctx_b.f;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2393:21 closure");
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    };
    ctx_cl_in();
}

struct CtxBoxSCClosureFieldIn {
    f: String,
}

pub fn ctrl_2_closure_field() {
    let _a = p("fixture.rs:2411:8 ctrl_2_closure_field");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2414:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSCClosureFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:2439:8 CtxImplSCFieldIfaceIn::run");
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

struct CtxBoxSCFieldIface {
    f: String,
}

pub fn ctrl_2_field_iface() {
    let _a = p("fixture.rs:2456:8 ctrl_2_field_iface");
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
        let _a = p("fixture.rs:2478:8 CtxImplSCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxSCIfaceFieldIn { f: String::new() };
        ctx_b_in.f = ctx_s_in;
        let ctx_src = ctx_b_in.f;
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

pub fn ctrl_2_iface_field() {
    let _a = p("fixture.rs:2495:8 ctrl_2_iface_field");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceField = &CtxImplSCIfaceField;
    ctx_r.run(ctx_s);
}

pub fn ctx_store_screfclosure(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:2502:8 ctx_store_screfclosure");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref_closure() {
    let _a = p("fixture.rs:2507:8 ctrl_2_ref_closure");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_screfclosure(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_src = ctx_arg;
    let ctx_cl_in = || {
        let _a = p("fixture.rs:2514:21 closure");
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    };
    ctx_cl_in();
}

pub fn ctx_store_scclosureref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:2528:8 ctx_store_scclosureref_in");
    *ctx_p_in = ctx_v_in;
}

pub fn ctrl_2_closure_ref() {
    let _a = p("fixture.rs:2533:8 ctrl_2_closure_ref");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2536:18 closure");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_scclosureref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:2561:8 CtxImplSCRefIfaceIn::run");
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

pub fn ctx_store_screfiface(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:2574:8 ctx_store_screfiface");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref_iface() {
    let _a = p("fixture.rs:2579:8 ctrl_2_ref_iface");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_screfiface(&mut ctx_slot, ctx_s);
    let ctx_arg = ctx_slot;
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerSCRefIfaceIn = &CtxImplSCRefIfaceIn;
    ctx_r_in.run(ctx_s_in);
}

pub fn ctx_store_scifaceref_in(ctx_p_in: &mut String, ctx_v_in: String) {
    let _a = p("fixture.rs:2590:8 ctx_store_scifaceref_in");
    *ctx_p_in = ctx_v_in;
}

trait CtxRunnerSCIfaceRef {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceRef;

impl CtxRunnerSCIfaceRef for CtxImplSCIfaceRef {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2602:8 CtxImplSCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: String = String::new();
        ctx_store_scifaceref_in(&mut ctx_slot_in, ctx_s_in);
        let ctx_src = ctx_slot_in;
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

pub fn ctrl_2_iface_ref() {
    let _a = p("fixture.rs:2619:8 ctrl_2_iface_ref");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceRef = &CtxImplSCIfaceRef;
    ctx_r.run(ctx_s);
}

pub fn ctrl_2_closure_closure() {
    let _a = p("fixture.rs:2626:8 ctrl_2_closure_closure");
    let ctx_arg = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:2629:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || {
            let _a = p("fixture.rs:2632:25 closure");
            let _k = ctx_src;
            let x = "c10".to_string();
            let y = "c20".to_string();
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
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
        let _a = p("fixture.rs:2655:8 CtxImplSCIfaceIfaceIn::run");
        let _k = ctx_src;
        let x = "c10".to_string();
        let y = "c20".to_string();
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        sink_string(r);
    }
}

trait CtxRunnerSCIfaceIface {
    fn run(&self, ctx_arg: String);
}

struct CtxImplSCIfaceIface;

impl CtxRunnerSCIfaceIface for CtxImplSCIfaceIface {
    fn run(&self, ctx_arg: String) {
        let _a = p("fixture.rs:2675:8 CtxImplSCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerSCIfaceIfaceIn = &CtxImplSCIfaceIfaceIn;
        ctx_r_in.run(ctx_s_in);
    }
}

pub fn ctrl_2_iface_iface() {
    let _a = p("fixture.rs:2683:8 ctrl_2_iface_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSCIfaceIface = &CtxImplSCIfaceIface;
    ctx_r.run(ctx_s);
}

pub fn ctx_gen_scgenericgeneric_in<CtxTIn: Into<String>>(ctx_p_in: CtxTIn) {
    let _a = p("fixture.rs:2690:8 ctx_gen_scgenericgeneric_in");
    let ctx_src: String = ctx_p_in.into();
    let _k = ctx_src;
    let x = "c10".to_string();
    let y = "c20".to_string();
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    sink_string(r);
}

pub fn ctrl_2_generic_generic() {
    let _a = p("fixture.rs:2703:8 ctrl_2_generic_generic");
    let ctx_s = source_string();
    ctx_gen_scgenericgeneric(ctx_s);
}

pub fn ctx_gen_scgenericgeneric<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:2709:8 ctx_gen_scgenericgeneric");
    let ctx_arg: String = ctx_p.into();
    let ctx_s_in = ctx_arg;
    ctx_gen_scgenericgeneric_in(ctx_s_in);
}
