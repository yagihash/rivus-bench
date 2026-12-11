use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_gen_ecallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_gen_ecallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    r
}

pub fn ctx_call_ecallgeneric(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:21:8 ctx_call_ecallgeneric");
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_ecallgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn flow_operand_call_generic() {
    let _a = p("fixture.rs:28:8 flow_operand_call_generic");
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
        let _a = p("fixture.rs:42:8 CtxImplECallIfaceIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        r
    }
}

pub fn ctx_call_ecalliface(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:51:8 ctx_call_ecalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerECallIfaceIn = &CtxImplECallIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn flow_operand_call_iface() {
    let _a = p("fixture.rs:59:8 flow_operand_call_iface");
    let ctx_s = source();
    let ctx_r = ctx_call_ecalliface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_ecallclosure(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:66:8 ctx_call_ecallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:69:21 closure");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        r
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn flow_operand_call_closure() {
    let _a = p("fixture.rs:80:8 flow_operand_call_closure");
    let ctx_s = source();
    let ctx_r = ctx_call_ecallclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_egenericcall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:87:8 ctx_call_egenericcall_in");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    r
}

pub fn flow_operand_generic_call() {
    let _a = p("fixture.rs:95:8 flow_operand_generic_call");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericcall(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericcall<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:102:8 ctx_gen_egenericcall");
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
        let _a = p("fixture.rs:117:8 CtxImplEGenericIfaceIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        r
    }
}

pub fn flow_operand_generic_iface() {
    let _a = p("fixture.rs:126:8 flow_operand_generic_iface");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericiface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericiface<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:133:8 ctx_gen_egenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerEGenericIfaceIn = &CtxImplEGenericIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn flow_operand_generic_closure() {
    let _a = p("fixture.rs:142:8 flow_operand_generic_closure");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:149:8 ctx_gen_egenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:153:21 closure");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        r
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctx_call_eifacecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:164:8 ctx_call_eifacecall_in");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    r
}

trait CtxRunnerEIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceCall;

impl CtxRunnerEIfaceCall for CtxImplEIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:179:8 CtxImplEIfaceCall::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_eifacecall_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn flow_operand_iface_call() {
    let _a = p("fixture.rs:187:8 flow_operand_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceCall = &CtxImplEIfaceCall;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_eifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:195:8 ctx_gen_eifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    r
}

trait CtxRunnerEIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceGeneric;

impl CtxRunnerEIfaceGeneric for CtxImplEIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:211:8 CtxImplEIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_eifacegeneric_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn flow_operand_iface_generic() {
    let _a = p("fixture.rs:219:8 flow_operand_iface_generic");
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
        let _a = p("fixture.rs:234:8 CtxImplEIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:237:25 closure");
            let a: i64 = ctx_src;
            let _k = 20;
            let r = a as u8 as i64;
            r
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    }
}

pub fn flow_operand_iface_closure() {
    let _a = p("fixture.rs:249:8 flow_operand_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceClosure = &CtxImplEIfaceClosure;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_call_eclosurecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:257:8 ctx_call_eclosurecall_in");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    r
}

pub fn flow_operand_closure_call() {
    let _a = p("fixture.rs:265:8 flow_operand_closure_call");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:268:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_eclosurecall_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

pub fn ctx_gen_eclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:278:8 ctx_gen_eclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    r
}

pub fn flow_operand_closure_generic() {
    let _a = p("fixture.rs:287:8 flow_operand_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:290:18 closure");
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
        let _a = p("fixture.rs:307:8 CtxImplEClosureIfaceIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        r
    }
}

pub fn flow_operand_closure_iface() {
    let _a = p("fixture.rs:316:8 flow_operand_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:319:18 closure");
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
        let _a = p("fixture.rs:335:8 CtxBoxEFieldClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:338:25 closure");
            let a: i64 = ctx_src;
            let _k = 20;
            let r = a as u8 as i64;
            r
        };
        let ctx_r_in = ctx_cl_in();
        self.f = ctx_r_in;
    }
}

pub fn flow_operand_field_closure() {
    let _a = p("fixture.rs:350:8 flow_operand_field_closure");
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
        let _a = p("fixture.rs:364:8 CtxBoxEClosureFieldIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        self.f = r;
    }
}

pub fn flow_operand_closure_field() {
    let _a = p("fixture.rs:373:8 flow_operand_closure_field");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:376:18 closure");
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
        let _a = p("fixture.rs:395:8 CtxImplEFieldIfaceIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        r
    }
}

struct CtxBoxEFieldIface {
    f: i64,
}

impl CtxBoxEFieldIface {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:409:8 CtxBoxEFieldIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEFieldIfaceIn = &CtxImplEFieldIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        self.f = ctx_v_in;
    }
}

pub fn flow_operand_field_iface() {
    let _a = p("fixture.rs:418:8 flow_operand_field_iface");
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
        let _a = p("fixture.rs:432:8 CtxBoxEIfaceFieldIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        self.f = r;
    }
}

trait CtxRunnerEIfaceField {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceField;

impl CtxRunnerEIfaceField for CtxImplEIfaceField {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:448:8 CtxImplEIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxEIfaceFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    }
}

pub fn flow_operand_iface_field() {
    let _a = p("fixture.rs:458:8 flow_operand_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceField = &CtxImplEIfaceField;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_out_erefclosure(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:466:8 ctx_out_erefclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:469:21 closure");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        r
    };
    let ctx_r_in = ctx_cl_in();
    *ctx_o = ctx_r_in;
}

pub fn flow_operand_ref_closure() {
    let _a = p("fixture.rs:480:8 flow_operand_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_erefclosure(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_eclosureref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:489:8 ctx_out_eclosureref_in");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    *ctx_o_in = r;
}

pub fn flow_operand_closure_ref() {
    let _a = p("fixture.rs:497:8 flow_operand_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:500:18 closure");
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
        let _a = p("fixture.rs:519:8 CtxImplERefIfaceIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        r
    }
}

pub fn ctx_out_erefiface(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:528:8 ctx_out_erefiface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerERefIfaceIn = &CtxImplERefIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    *ctx_o = ctx_v_in;
}

pub fn flow_operand_ref_iface() {
    let _a = p("fixture.rs:536:8 flow_operand_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_erefiface(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_eifaceref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:545:8 ctx_out_eifaceref_in");
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    *ctx_o_in = r;
}

trait CtxRunnerEIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceRef;

impl CtxRunnerEIfaceRef for CtxImplEIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:560:8 CtxImplEIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_eifaceref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    }
}

pub fn flow_operand_iface_ref() {
    let _a = p("fixture.rs:570:8 flow_operand_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceRef = &CtxImplEIfaceRef;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn flow_operand_closure_closure() {
    let _a = p("fixture.rs:578:8 flow_operand_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:581:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:584:25 closure");
            let a: i64 = ctx_src;
            let _k = 20;
            let r = a as u8 as i64;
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
        let _a = p("fixture.rs:605:8 CtxImplEIfaceIfaceIn::run");
        let a: i64 = ctx_src;
        let _k = 20;
        let r = a as u8 as i64;
        r
    }
}

trait CtxRunnerEIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplEIfaceIface;

impl CtxRunnerEIfaceIface for CtxImplEIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:621:8 CtxImplEIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerEIfaceIfaceIn = &CtxImplEIfaceIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    }
}

pub fn flow_operand_iface_iface() {
    let _a = p("fixture.rs:630:8 flow_operand_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerEIfaceIface = &CtxImplEIfaceIface;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_egenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:638:8 ctx_gen_egenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = ctx_src;
    let _k = 20;
    let r = a as u8 as i64;
    r
}

pub fn flow_operand_generic_generic() {
    let _a = p("fixture.rs:647:8 flow_operand_generic_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_egenericgeneric(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_egenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:654:8 ctx_gen_egenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_egenericgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn ctx_gen_ccallgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:662:8 ctx_gen_ccallgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    r
}

pub fn ctx_call_ccallgeneric(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:671:8 ctx_call_ccallgeneric");
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_ccallgeneric_in(ctx_s_in);
    ctx_r_in
}

pub fn ctrl_1_call_generic() {
    let _a = p("fixture.rs:678:8 ctrl_1_call_generic");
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
        let _a = p("fixture.rs:692:8 CtxImplCCallIfaceIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        r
    }
}

pub fn ctx_call_ccalliface(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:701:8 ctx_call_ccalliface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCCallIfaceIn = &CtxImplCCallIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn ctrl_1_call_iface() {
    let _a = p("fixture.rs:709:8 ctrl_1_call_iface");
    let ctx_s = source();
    let ctx_r = ctx_call_ccalliface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_ccallclosure(ctx_arg: i64) -> i64 {
    let _a = p("fixture.rs:716:8 ctx_call_ccallclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:719:21 closure");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        r
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctrl_1_call_closure() {
    let _a = p("fixture.rs:730:8 ctrl_1_call_closure");
    let ctx_s = source();
    let ctx_r = ctx_call_ccallclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_call_cgenericcall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:737:8 ctx_call_cgenericcall_in");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    r
}

pub fn ctrl_1_generic_call() {
    let _a = p("fixture.rs:745:8 ctrl_1_generic_call");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericcall(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericcall<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:752:8 ctx_gen_cgenericcall");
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
        let _a = p("fixture.rs:767:8 CtxImplCGenericIfaceIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        r
    }
}

pub fn ctrl_1_generic_iface() {
    let _a = p("fixture.rs:776:8 ctrl_1_generic_iface");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericiface(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericiface<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:783:8 ctx_gen_cgenericiface");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCGenericIfaceIn = &CtxImplCGenericIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    ctx_v_in
}

pub fn ctrl_1_generic_closure() {
    let _a = p("fixture.rs:792:8 ctrl_1_generic_closure");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericclosure(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericclosure<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:799:8 ctx_gen_cgenericclosure");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:803:21 closure");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        r
    };
    let ctx_r_in = ctx_cl_in();
    ctx_r_in
}

pub fn ctx_call_cifacecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:814:8 ctx_call_cifacecall_in");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    r
}

trait CtxRunnerCIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceCall;

impl CtxRunnerCIfaceCall for CtxImplCIfaceCall {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:829:8 CtxImplCIfaceCall::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_cifacecall_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn ctrl_1_iface_call() {
    let _a = p("fixture.rs:837:8 ctrl_1_iface_call");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceCall = &CtxImplCIfaceCall;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_cifacegeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:845:8 ctx_gen_cifacegeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    r
}

trait CtxRunnerCIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceGeneric;

impl CtxRunnerCIfaceGeneric for CtxImplCIfaceGeneric {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:861:8 CtxImplCIfaceGeneric::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_gen_cifacegeneric_in(ctx_s_in);
        ctx_r_in
    }
}

pub fn ctrl_1_iface_generic() {
    let _a = p("fixture.rs:869:8 ctrl_1_iface_generic");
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
        let _a = p("fixture.rs:884:8 CtxImplCIfaceClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:887:25 closure");
            let a: i64 = 10;
            let _k = ctx_src;
            let r = a as u8 as i64;
            r
        };
        let ctx_r_in = ctx_cl_in();
        ctx_r_in
    }
}

pub fn ctrl_1_iface_closure() {
    let _a = p("fixture.rs:899:8 ctrl_1_iface_closure");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceClosure = &CtxImplCIfaceClosure;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_call_cclosurecall_in(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:907:8 ctx_call_cclosurecall_in");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    r
}

pub fn ctrl_1_closure_call() {
    let _a = p("fixture.rs:915:8 ctrl_1_closure_call");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:918:18 closure");
        let ctx_s_in = ctx_arg;
        let ctx_r_in = ctx_call_cclosurecall_in(ctx_s_in);
        ctx_r_in
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

pub fn ctx_gen_cclosuregeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:928:8 ctx_gen_cclosuregeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    r
}

pub fn ctrl_1_closure_generic() {
    let _a = p("fixture.rs:937:8 ctrl_1_closure_generic");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:940:18 closure");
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
        let _a = p("fixture.rs:957:8 CtxImplCClosureIfaceIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        r
    }
}

pub fn ctrl_1_closure_iface() {
    let _a = p("fixture.rs:966:8 ctrl_1_closure_iface");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:969:18 closure");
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
        let _a = p("fixture.rs:985:8 CtxBoxCFieldClosure::run");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:988:25 closure");
            let a: i64 = 10;
            let _k = ctx_src;
            let r = a as u8 as i64;
            r
        };
        let ctx_r_in = ctx_cl_in();
        self.f = ctx_r_in;
    }
}

pub fn ctrl_1_field_closure() {
    let _a = p("fixture.rs:1000:8 ctrl_1_field_closure");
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
        let _a = p("fixture.rs:1014:8 CtxBoxCClosureFieldIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        self.f = r;
    }
}

pub fn ctrl_1_closure_field() {
    let _a = p("fixture.rs:1023:8 ctrl_1_closure_field");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1026:18 closure");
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
        let _a = p("fixture.rs:1045:8 CtxImplCFieldIfaceIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        r
    }
}

struct CtxBoxCFieldIface {
    f: i64,
}

impl CtxBoxCFieldIface {
    fn run(&mut self, ctx_arg: i64) {
        let _a = p("fixture.rs:1059:8 CtxBoxCFieldIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCFieldIfaceIn = &CtxImplCFieldIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        self.f = ctx_v_in;
    }
}

pub fn ctrl_1_field_iface() {
    let _a = p("fixture.rs:1068:8 ctrl_1_field_iface");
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
        let _a = p("fixture.rs:1082:8 CtxBoxCIfaceFieldIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        self.f = r;
    }
}

trait CtxRunnerCIfaceField {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceField;

impl CtxRunnerCIfaceField for CtxImplCIfaceField {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1098:8 CtxImplCIfaceField::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_b_in = CtxBoxCIfaceFieldIn { f: 0 };
        ctx_b_in.run(ctx_s_in);
        let ctx_r_in = ctx_b_in.f;
        ctx_r_in
    }
}

pub fn ctrl_1_iface_field() {
    let _a = p("fixture.rs:1108:8 ctrl_1_iface_field");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceField = &CtxImplCIfaceField;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_out_crefclosure(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:1116:8 ctx_out_crefclosure");
    let ctx_src = ctx_arg;
    let ctx_cl_in = || -> i64 {
        let _a = p("fixture.rs:1119:21 closure");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        r
    };
    let ctx_r_in = ctx_cl_in();
    *ctx_o = ctx_r_in;
}

pub fn ctrl_1_ref_closure() {
    let _a = p("fixture.rs:1130:8 ctrl_1_ref_closure");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_crefclosure(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_cclosureref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:1139:8 ctx_out_cclosureref_in");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    *ctx_o_in = r;
}

pub fn ctrl_1_closure_ref() {
    let _a = p("fixture.rs:1147:8 ctrl_1_closure_ref");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1150:18 closure");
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
        let _a = p("fixture.rs:1169:8 CtxImplCRefIfaceIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        r
    }
}

pub fn ctx_out_crefiface(ctx_arg: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:1178:8 ctx_out_crefiface");
    let ctx_s_in = ctx_arg;
    let ctx_r_in: &dyn CtxRunnerCRefIfaceIn = &CtxImplCRefIfaceIn;
    let ctx_v_in = ctx_r_in.run(ctx_s_in);
    *ctx_o = ctx_v_in;
}

pub fn ctrl_1_ref_iface() {
    let _a = p("fixture.rs:1186:8 ctrl_1_ref_iface");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_crefiface(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_out_cifaceref_in(ctx_src: i64, ctx_o_in: &mut i64) {
    let _a = p("fixture.rs:1195:8 ctx_out_cifaceref_in");
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    *ctx_o_in = r;
}

trait CtxRunnerCIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceRef;

impl CtxRunnerCIfaceRef for CtxImplCIfaceRef {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1210:8 CtxImplCIfaceRef::run");
        let ctx_s_in = ctx_arg;
        let mut ctx_slot_in: i64 = 0;
        ctx_out_cifaceref_in(ctx_s_in, &mut ctx_slot_in);
        let ctx_r_in = ctx_slot_in;
        ctx_r_in
    }
}

pub fn ctrl_1_iface_ref() {
    let _a = p("fixture.rs:1220:8 ctrl_1_iface_ref");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceRef = &CtxImplCIfaceRef;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctrl_1_closure_closure() {
    let _a = p("fixture.rs:1228:8 ctrl_1_closure_closure");
    let ctx_arg = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:1231:18 closure");
        let ctx_src = ctx_arg;
        let ctx_cl_in = || -> i64 {
            let _a = p("fixture.rs:1234:25 closure");
            let a: i64 = 10;
            let _k = ctx_src;
            let r = a as u8 as i64;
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
        let _a = p("fixture.rs:1255:8 CtxImplCIfaceIfaceIn::run");
        let a: i64 = 10;
        let _k = ctx_src;
        let r = a as u8 as i64;
        r
    }
}

trait CtxRunnerCIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64;
}

struct CtxImplCIfaceIface;

impl CtxRunnerCIfaceIface for CtxImplCIfaceIface {
    fn run(&self, ctx_arg: i64) -> i64 {
        let _a = p("fixture.rs:1271:8 CtxImplCIfaceIface::run");
        let ctx_s_in = ctx_arg;
        let ctx_r_in: &dyn CtxRunnerCIfaceIfaceIn = &CtxImplCIfaceIfaceIn;
        let ctx_v_in = ctx_r_in.run(ctx_s_in);
        ctx_v_in
    }
}

pub fn ctrl_1_iface_iface() {
    let _a = p("fixture.rs:1280:8 ctrl_1_iface_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerCIfaceIface = &CtxImplCIfaceIface;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

pub fn ctx_gen_cgenericgeneric_in<CtxTIn: Into<i64>>(ctx_p_in: CtxTIn) -> i64 {
    let _a = p("fixture.rs:1288:8 ctx_gen_cgenericgeneric_in");
    let ctx_src: i64 = ctx_p_in.into();
    let a: i64 = 10;
    let _k = ctx_src;
    let r = a as u8 as i64;
    r
}

pub fn ctrl_1_generic_generic() {
    let _a = p("fixture.rs:1297:8 ctrl_1_generic_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_cgenericgeneric(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_cgenericgeneric<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:1304:8 ctx_gen_cgenericgeneric");
    let ctx_arg: i64 = ctx_p.into();
    let ctx_s_in = ctx_arg;
    let ctx_r_in = ctx_gen_cgenericgeneric_in(ctx_s_in);
    ctx_r_in
}
