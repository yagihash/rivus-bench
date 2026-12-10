use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_dog_impl_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_dog_impl_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:22:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:31:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:39:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:48:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:54:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let cat = FlCat { v: 20 };
        let u: i64 = 30;
        let o: Box<dyn FlN<i64> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        r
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
        let _a = p("fixture.rs:82:8 CtxObjE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:87:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:96:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:104:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:113:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:119:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let cat = FlCat { v: 20 };
        let u: i64 = 30;
        let o: Box<dyn FlN<i64> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        r
    }
}

pub fn flow_dog_impl_any_method() {
    let _a = p("fixture.rs:138:8 flow_dog_impl_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:150:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:153:34 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:158:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:167:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:175:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:184:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:190:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: 10 };
        let cat = FlCat { v: 20 };
        let u: i64 = ctx_src;
        let o: Box<dyn FlN<i64> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        r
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
        let _a = p("fixture.rs:218:8 CtxObjC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:223:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:232:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:240:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:249:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:255:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: 10 };
        let cat = FlCat { v: 20 };
        let u: i64 = ctx_src;
        let o: Box<dyn FlN<i64> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        r
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:274:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    let ctx_r = ctx_o.run(ctx_s);
    sink(ctx_r);
}
