use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:17:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:26:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:34:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:43:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:49:12 FlCat::fl_n");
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

pub fn flow_dog_impl_call() {
    let _a = p("fixture.rs:67:8 flow_dog_impl_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_dog_impl_generic() {
    let _a = p("fixture.rs:74:8 flow_dog_impl_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:81:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:87:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:96:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:104:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:113:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:119:12 FlCat::fl_n");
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

pub fn flow_dog_impl_closure() {
    let _a = p("fixture.rs:137:8 flow_dog_impl_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:140:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:145:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:154:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:162:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:171:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:177:16 FlCat::fl_n");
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
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:205:8 CtxImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:210:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:219:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:227:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:236:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:242:16 FlCat::fl_n");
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

pub fn flow_dog_impl_iface() {
    let _a = p("fixture.rs:261:8 flow_dog_impl_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:274:8 CtxBoxE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:279:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:288:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:296:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:305:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:311:16 FlCat::fl_n");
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
        self.f = r;
    }
}

pub fn flow_dog_impl_field() {
    let _a = p("fixture.rs:330:8 flow_dog_impl_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:339:8 ctx_elem_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:344:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:353:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:361:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:370:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:376:12 FlCat::fl_n");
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
    [r]
}

pub fn flow_dog_impl_elem() {
    let _a = p("fixture.rs:394:8 flow_dog_impl_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:402:8 ctx_out_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:407:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:416:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:424:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:433:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:439:12 FlCat::fl_n");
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
    *ctx_o = r;
}

pub fn flow_dog_impl_ref() {
    let _a = p("fixture.rs:457:8 flow_dog_impl_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:466:8 ctx_call_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:471:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:480:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:488:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:497:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:503:12 FlCat::fl_n");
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

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:521:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:528:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:535:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:541:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:550:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:558:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:567:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:573:12 FlCat::fl_n");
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:591:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:594:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:599:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:608:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:616:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:625:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:631:16 FlCat::fl_n");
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
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:659:8 CtxImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:664:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:673:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:681:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:690:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:696:16 FlCat::fl_n");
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

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:715:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:728:8 CtxBoxC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:733:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:742:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:750:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:759:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:765:16 FlCat::fl_n");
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
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:784:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:793:8 ctx_elem_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:798:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:807:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:815:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:824:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:830:12 FlCat::fl_n");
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
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:848:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:856:8 ctx_out_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:861:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:870:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:878:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:887:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:893:12 FlCat::fl_n");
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
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:911:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
