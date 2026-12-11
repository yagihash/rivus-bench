use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_operand_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_operand_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:23:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        sink(r ^ q.0);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:46:8 CtxObjE::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:52:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = ctx_src;
        let _k = 20;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        sink(r ^ q.0);
    }
}

pub fn flow_operand_any_method() {
    let _a = p("fixture.rs:67:8 flow_operand_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:78:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:81:34 closure");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:87:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        sink(r ^ q.0);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:110:8 CtxObjC::run");
        struct OvN(i64);
        
        impl std::ops::Not for OvN {
            type Output = OvN;
            fn not(self) -> OvN {
                let _a = p("fixture.rs:116:16 not");
                OvN(!self.0)
            }
        }
        let a: i64 = 10;
        let _k = ctx_src;
        let r = !a;
        let c: i64 = 30;
        let w = OvN(c);
        let q = !w;
        sink(r ^ q.0);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:131:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
