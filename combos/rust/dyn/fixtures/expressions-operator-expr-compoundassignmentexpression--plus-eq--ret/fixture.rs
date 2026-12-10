use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_left_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_left_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:25:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:30:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:37:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:42:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:51:16 add_assign");
                self.0.plus_assign(&o.0);
            }
        }
        let mut x: i64 = ctx_src;
        let y: i64 = 20;
        let _k = 30;
        x += &y;
        let d: i64 = 40;
        let e: i64 = 50;
        let mut w = OvA(d);
        let v = OvA(e);
        w += v;
        let o = x.join(w.0);
        o
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:79:8 CtxObjE::run");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:87:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:92:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:99:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:104:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:113:16 add_assign");
                self.0.plus_assign(&o.0);
            }
        }
        let mut x: i64 = ctx_src;
        let y: i64 = 20;
        let _k = 30;
        x += &y;
        let d: i64 = 40;
        let e: i64 = 50;
        let mut w = OvA(d);
        let v = OvA(e);
        w += v;
        let o = x.join(w.0);
        o
    }
}

pub fn flow_left_any_method() {
    let _a = p("fixture.rs:132:8 flow_left_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:144:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:147:34 closure");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:155:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:160:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:167:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:172:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:181:16 add_assign");
                self.0.plus_assign(&o.0);
            }
        }
        let mut x: i64 = 10;
        let y: i64 = 20;
        let _k = ctx_src;
        x += &y;
        let d: i64 = 40;
        let e: i64 = 50;
        let mut w = OvA(d);
        let v = OvA(e);
        w += v;
        let o = x.join(w.0);
        o
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:209:8 CtxObjC::run");
        trait OvJ: Sized {
            fn plus_assign(&mut self, o: &Self);
            fn join(self, o: Self) -> Self;
        }
        
        impl OvJ for i64 {
            fn plus_assign(&mut self, o: &i64) {
                let _a = p("fixture.rs:217:16 plus_assign");
                *self += o;
            }
        
            fn join(self, o: i64) -> i64 {
                let _a = p("fixture.rs:222:16 join");
                self ^ o
            }
        }
        
        impl OvJ for String {
            fn plus_assign(&mut self, o: &String) {
                let _a = p("fixture.rs:229:16 plus_assign");
                self.push_str(o);
            }
        
            fn join(self, o: String) -> String {
                let _a = p("fixture.rs:234:16 join");
                self + &o
            }
        }
        
        struct OvA<T>(T);
        
        impl<T: OvJ> std::ops::AddAssign for OvA<T> {
            fn add_assign(&mut self, o: OvA<T>) {
                let _a = p("fixture.rs:243:16 add_assign");
                self.0.plus_assign(&o.0);
            }
        }
        let mut x: i64 = 10;
        let y: i64 = 20;
        let _k = ctx_src;
        x += &y;
        let d: i64 = 40;
        let e: i64 = 50;
        let mut w = OvA(d);
        let v = OvA(e);
        w += v;
        let o = x.join(w.0);
        o
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:262:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
