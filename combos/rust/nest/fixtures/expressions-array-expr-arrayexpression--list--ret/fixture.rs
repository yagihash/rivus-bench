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
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn ctx_call_ecallgeneric(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:25:8 ctx_call_ecallgeneric");
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_ecallgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn flow_first_call_generic() {
    let _a = p("fixture.rs:32:8 flow_first_call_generic");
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
        let _a = p("fixture.rs:46:8 CtxImplECallIfaceIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn ctx_call_ecalliface(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:59:8 ctx_call_ecalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerECallIfaceIn = &CtxImplECallIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn flow_first_call_iface() {
    let _a = p("fixture.rs:67:8 flow_first_call_iface");
    let ctx_s = source();
    let ctx_r = ctx_call_ecalliface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_ecallclosure(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:74:8 ctx_call_ecallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:77:21 closure");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn flow_first_call_closure() {
    let _a = p("fixture.rs:92:8 flow_first_call_closure");
    let ctx_s = source();
    let ctx_r = ctx_call_ecallclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_egenericcall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:99:8 ctx_call_egenericcall_in");
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn flow_first_generic_call() {
    let _a = p("fixture.rs:111:8 flow_first_generic_call");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericcall(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericcall<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:118:8 ctx_gen_egenericcall");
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
        let _a = p("fixture.rs:133:8 CtxImplEGenericIfaceIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn flow_first_generic_iface() {
    let _a = p("fixture.rs:146:8 flow_first_generic_iface");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericiface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericiface<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:153:8 ctx_gen_egenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerEGenericIfaceIn = &CtxImplEGenericIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn flow_first_generic_closure() {
    let _a = p("fixture.rs:162:8 flow_first_generic_closure");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:169:8 ctx_gen_egenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:173:21 closure");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctx_call_eifacecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:188:8 ctx_call_eifacecall_in");
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

trait CtxRunnerEIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceCall;

impl CtxRunnerEIfaceCall for CtxImplEIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:207:8 CtxImplEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_eifacecall_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn flow_first_iface_call() {
    let _a = p("fixture.rs:215:8 flow_first_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceCall = &CtxImplEIfaceCall;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_eifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:223:8 ctx_gen_eifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

trait CtxRunnerEIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceGeneric;

impl CtxRunnerEIfaceGeneric for CtxImplEIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:243:8 CtxImplEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_eifacegeneric_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn flow_first_iface_generic() {
    let _a = p("fixture.rs:251:8 flow_first_iface_generic");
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
        let _a = p("fixture.rs:266:8 CtxImplEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:269:25 closure");
            let _k = 30;
            let x = ctx_src;
            let y = 20;
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
            r
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    }
}

pub fn flow_first_iface_closure() {
    let _a = p("fixture.rs:285:8 flow_first_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceClosure = &CtxImplEIfaceClosure;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_call_eclosurecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:293:8 ctx_call_eclosurecall_in");
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn flow_first_closure_call() {
    let _a = p("fixture.rs:305:8 flow_first_closure_call");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:308:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_eclosurecall_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

pub fn ctx_gen_eclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:318:8 ctx_gen_eclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn flow_first_closure_generic() {
    let _a = p("fixture.rs:331:8 flow_first_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:334:18 closure");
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
        let _a = p("fixture.rs:351:8 CtxImplEClosureIfaceIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn flow_first_closure_iface() {
    let _a = p("fixture.rs:364:8 flow_first_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:367:18 closure");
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
        let _a = p("fixture.rs:383:8 CtxBoxEFieldClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:386:25 closure");
            let _k = 30;
            let x = ctx_src;
            let y = 20;
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
            r
        };
        let ctx_r_in = ctx_cl_in();
        self.f = ctx_r_in;
    }
}

pub fn flow_first_field_closure() {
    let _a = p("fixture.rs:402:8 flow_first_field_closure");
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
        let _a = p("fixture.rs:416:8 CtxBoxEClosureFieldIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        self.f = r;
    }
}

pub fn flow_first_closure_field() {
    let _a = p("fixture.rs:429:8 flow_first_closure_field");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:432:18 closure");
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
        let _a = p("fixture.rs:451:8 CtxImplEFieldIfaceIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

struct CtxBoxEFieldIface {
    f: i64,
}

impl CtxBoxEFieldIface {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:469:8 CtxBoxEFieldIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEFieldIfaceIn = &CtxImplEFieldIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        self.f = ctx_v_in;
    }
}

pub fn flow_first_field_iface() {
    let _a = p("fixture.rs:478:8 flow_first_field_iface");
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
        let _a = p("fixture.rs:492:8 CtxBoxEIfaceFieldIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        self.f = r;
    }
}

trait CtxRunnerEIfaceField {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceField;

impl CtxRunnerEIfaceField for CtxImplEIfaceField {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:512:8 CtxImplEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEIfaceFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    }
}

pub fn flow_first_iface_field() {
    let _a = p("fixture.rs:522:8 flow_first_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceField = &CtxImplEIfaceField;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_out_erefclosure(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:530:8 ctx_out_erefclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:533:21 closure");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    };
    let ctx_r_in = ctx_cl_in();
    *ctx_o = ctx_r_in;
}

pub fn flow_first_ref_closure() {
    let _a = p("fixture.rs:548:8 flow_first_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_erefclosure(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_eclosureref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:557:8 ctx_out_eclosureref_in");
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    *ctx_o_in = r;
}

pub fn flow_first_closure_ref() {
    let _a = p("fixture.rs:569:8 flow_first_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:572:18 closure");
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
        let _a = p("fixture.rs:591:8 CtxImplERefIfaceIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn ctx_out_erefiface(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:604:8 ctx_out_erefiface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerERefIfaceIn = &CtxImplERefIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    *ctx_o = ctx_v_in;
}

pub fn flow_first_ref_iface() {
    let _a = p("fixture.rs:612:8 flow_first_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_erefiface(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_eifaceref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:621:8 ctx_out_eifaceref_in");
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    *ctx_o_in = r;
}

trait CtxRunnerEIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceRef;

impl CtxRunnerEIfaceRef for CtxImplEIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:640:8 CtxImplEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_eifaceref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    }
}

pub fn flow_first_iface_ref() {
    let _a = p("fixture.rs:650:8 flow_first_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceRef = &CtxImplEIfaceRef;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn flow_first_closure_closure() {
    let _a = p("fixture.rs:658:8 flow_first_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:661:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:664:25 closure");
            let _k = 30;
            let x = ctx_src;
            let y = 20;
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
            r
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
        let _a = p("fixture.rs:689:8 CtxImplEIfaceIfaceIn::run");
        let _k = 30;
        let x = ctx_src;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

trait CtxRunnerEIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceIface;

impl CtxRunnerEIfaceIface for CtxImplEIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:709:8 CtxImplEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEIfaceIfaceIn = &CtxImplEIfaceIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    }
}

pub fn flow_first_iface_iface() {
    let _a = p("fixture.rs:718:8 flow_first_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceIface = &CtxImplEIfaceIface;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_egenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:726:8 ctx_gen_egenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = 30;
    let x = ctx_src;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn flow_first_generic_generic() {
    let _a = p("fixture.rs:739:8 flow_first_generic_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericgeneric(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:746:8 ctx_gen_egenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_egenericgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn ctx_gen_ccallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:754:8 ctx_gen_ccallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn ctx_call_ccallgeneric(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:767:8 ctx_call_ccallgeneric");
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_ccallgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn ctrl_1_call_generic() {
    let _a = p("fixture.rs:774:8 ctrl_1_call_generic");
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
        let _a = p("fixture.rs:788:8 CtxImplCCallIfaceIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn ctx_call_ccalliface(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:801:8 ctx_call_ccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCCallIfaceIn = &CtxImplCCallIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn ctrl_1_call_iface() {
    let _a = p("fixture.rs:809:8 ctrl_1_call_iface");
    let ctx_s = source();
    let ctx_r = ctx_call_ccalliface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_ccallclosure(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:816:8 ctx_call_ccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:819:21 closure");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctrl_1_call_closure() {
    let _a = p("fixture.rs:834:8 ctrl_1_call_closure");
    let ctx_s = source();
    let ctx_r = ctx_call_ccallclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_cgenericcall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:841:8 ctx_call_cgenericcall_in");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn ctrl_1_generic_call() {
    let _a = p("fixture.rs:853:8 ctrl_1_generic_call");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericcall(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericcall<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:860:8 ctx_gen_cgenericcall");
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
        let _a = p("fixture.rs:875:8 CtxImplCGenericIfaceIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn ctrl_1_generic_iface() {
    let _a = p("fixture.rs:888:8 ctrl_1_generic_iface");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericiface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericiface<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:895:8 ctx_gen_cgenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCGenericIfaceIn = &CtxImplCGenericIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn ctrl_1_generic_closure() {
    let _a = p("fixture.rs:904:8 ctrl_1_generic_closure");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:911:8 ctx_gen_cgenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:915:21 closure");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctx_call_cifacecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:930:8 ctx_call_cifacecall_in");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

trait CtxRunnerCIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceCall;

impl CtxRunnerCIfaceCall for CtxImplCIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:949:8 CtxImplCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_cifacecall_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn ctrl_1_iface_call() {
    let _a = p("fixture.rs:957:8 ctrl_1_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceCall = &CtxImplCIfaceCall;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_cifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:965:8 ctx_gen_cifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

trait CtxRunnerCIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceGeneric;

impl CtxRunnerCIfaceGeneric for CtxImplCIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:985:8 CtxImplCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_cifacegeneric_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn ctrl_1_iface_generic() {
    let _a = p("fixture.rs:993:8 ctrl_1_iface_generic");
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
        let _a = p("fixture.rs:1008:8 CtxImplCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:1011:25 closure");
            let _k = ctx_src;
            let x = 10;
            let y = 20;
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
            r
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    }
}

pub fn ctrl_1_iface_closure() {
    let _a = p("fixture.rs:1027:8 ctrl_1_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceClosure = &CtxImplCIfaceClosure;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_call_cclosurecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:1035:8 ctx_call_cclosurecall_in");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn ctrl_1_closure_call() {
    let _a = p("fixture.rs:1047:8 ctrl_1_closure_call");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1050:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_cclosurecall_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

pub fn ctx_gen_cclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:1060:8 ctx_gen_cclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn ctrl_1_closure_generic() {
    let _a = p("fixture.rs:1073:8 ctrl_1_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1076:18 closure");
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
        let _a = p("fixture.rs:1093:8 CtxImplCClosureIfaceIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn ctrl_1_closure_iface() {
    let _a = p("fixture.rs:1106:8 ctrl_1_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1109:18 closure");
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
        let _a = p("fixture.rs:1125:8 CtxBoxCFieldClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:1128:25 closure");
            let _k = ctx_src;
            let x = 10;
            let y = 20;
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
            r
        };
        let ctx_r_in = ctx_cl_in();
        self.f = ctx_r_in;
    }
}

pub fn ctrl_1_field_closure() {
    let _a = p("fixture.rs:1144:8 ctrl_1_field_closure");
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
        let _a = p("fixture.rs:1158:8 CtxBoxCClosureFieldIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        self.f = r;
    }
}

pub fn ctrl_1_closure_field() {
    let _a = p("fixture.rs:1171:8 ctrl_1_closure_field");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1174:18 closure");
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
        let _a = p("fixture.rs:1193:8 CtxImplCFieldIfaceIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

struct CtxBoxCFieldIface {
    f: i64,
}

impl CtxBoxCFieldIface {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:1211:8 CtxBoxCFieldIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCFieldIfaceIn = &CtxImplCFieldIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        self.f = ctx_v_in;
    }
}

pub fn ctrl_1_field_iface() {
    let _a = p("fixture.rs:1220:8 ctrl_1_field_iface");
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
        let _a = p("fixture.rs:1234:8 CtxBoxCIfaceFieldIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        self.f = r;
    }
}

trait CtxRunnerCIfaceField {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceField;

impl CtxRunnerCIfaceField for CtxImplCIfaceField {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1254:8 CtxImplCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCIfaceFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    }
}

pub fn ctrl_1_iface_field() {
    let _a = p("fixture.rs:1264:8 ctrl_1_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceField = &CtxImplCIfaceField;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_out_crefclosure(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:1272:8 ctx_out_crefclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:1275:21 closure");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    };
    let ctx_r_in = ctx_cl_in();
    *ctx_o = ctx_r_in;
}

pub fn ctrl_1_ref_closure() {
    let _a = p("fixture.rs:1290:8 ctrl_1_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_crefclosure(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_cclosureref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:1299:8 ctx_out_cclosureref_in");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    *ctx_o_in = r;
}

pub fn ctrl_1_closure_ref() {
    let _a = p("fixture.rs:1311:8 ctrl_1_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1314:18 closure");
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
        let _a = p("fixture.rs:1333:8 CtxImplCRefIfaceIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

pub fn ctx_out_crefiface(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:1346:8 ctx_out_crefiface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCRefIfaceIn = &CtxImplCRefIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    *ctx_o = ctx_v_in;
}

pub fn ctrl_1_ref_iface() {
    let _a = p("fixture.rs:1354:8 ctrl_1_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_crefiface(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_cifaceref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:1363:8 ctx_out_cifaceref_in");
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    *ctx_o_in = r;
}

trait CtxRunnerCIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceRef;

impl CtxRunnerCIfaceRef for CtxImplCIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1382:8 CtxImplCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_cifaceref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    }
}

pub fn ctrl_1_iface_ref() {
    let _a = p("fixture.rs:1392:8 ctrl_1_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceRef = &CtxImplCIfaceRef;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctrl_1_closure_closure() {
    let _a = p("fixture.rs:1400:8 ctrl_1_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1403:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:1406:25 closure");
            let _k = ctx_src;
            let x = 10;
            let y = 20;
            let a = [x, y];
            let first = a[0].clone();
            let second = a[1].clone();
            let r = if crate::rt::d() { first } else { second };
            r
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
        let _a = p("fixture.rs:1431:8 CtxImplCIfaceIfaceIn::run");
        let _k = ctx_src;
        let x = 10;
        let y = 20;
        let a = [x, y];
        let first = a[0].clone();
        let second = a[1].clone();
        let r = if crate::rt::d() { first } else { second };
        r
    }
}

trait CtxRunnerCIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceIface;

impl CtxRunnerCIfaceIface for CtxImplCIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1451:8 CtxImplCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCIfaceIfaceIn = &CtxImplCIfaceIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    }
}

pub fn ctrl_1_iface_iface() {
    let _a = p("fixture.rs:1460:8 ctrl_1_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceIface = &CtxImplCIfaceIface;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_cgenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:1468:8 ctx_gen_cgenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let _k = ctx_src;
    let x = 10;
    let y = 20;
    let a = [x, y];
    let first = a[0].clone();
    let second = a[1].clone();
    let r = if crate::rt::d() { first } else { second };
    r
}

pub fn ctrl_1_generic_generic() {
    let _a = p("fixture.rs:1481:8 ctrl_1_generic_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericgeneric(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:1488:8 ctx_gen_cgenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_cgenericgeneric_in(ctx_s_in);
    ctx_r_in
}
