use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_read_shared_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_read_shared_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:21:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:27:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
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
        let _a = p("fixture.rs:50:8 CtxObjE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:54:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:60:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = ctx_src;
        let mut m: i64 = 20;
        let u: i64 = 30;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    }
}

pub fn flow_read_shared_any_method() {
    let _a = p("fixture.rs:75:8 flow_read_shared_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:86:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:89:34 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:93:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:99:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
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
        let _a = p("fixture.rs:122:8 CtxObjC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:126:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:132:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: i64 = 10;
        let mut m: i64 = 20;
        let u: i64 = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink(m);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:147:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_read_shared_string_any_downcast() {
    let _a = p("fixture.rs:158:8 flow_read_shared_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:161:35 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:165:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:171:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = ctx_src;
        let mut m: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjSE;

impl CtxObjSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:194:8 CtxObjSE::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:198:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:204:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = ctx_src;
        let mut m: String = "c20".to_string();
        let u: String = "c30".to_string();
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    }
}

pub fn flow_read_shared_string_any_method() {
    let _a = p("fixture.rs:219:8 flow_read_shared_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:230:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:233:35 closure");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:237:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:243:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = "c10".to_string();
        let mut m: String = "c20".to_string();
        let u: String = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjSC;

impl CtxObjSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:266:8 CtxObjSC::run");
        trait FlAcc { fn fl_acc(&mut self, o: &Self); }
        impl FlAcc for i64 {
            fn fl_acc(&mut self, o: &i64) {
                let _a = p("fixture.rs:270:16 FlAcc::fl_acc");
                *self += *o;
            }
        }
        impl FlAcc for String {
            fn fl_acc(&mut self, o: &String) {
                let _a = p("fixture.rs:276:16 FlAcc::fl_acc");
                self.push_str(o);
            }
        }
        let a: String = "c10".to_string();
        let mut m: String = "c20".to_string();
        let u: String = ctx_src;
        let r = &a;
        let w = &mut m;
        (*w).fl_acc(&*r);
        sink_string(m);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:291:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
