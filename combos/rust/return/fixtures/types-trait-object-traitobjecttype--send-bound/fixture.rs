use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:20:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:29:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:37:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:46:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:52:12 FlCat::fl_n");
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
    let _a = p("fixture.rs:70:8 flow_dog_impl_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_dog_impl_generic() {
    let _a = p("fixture.rs:77:8 flow_dog_impl_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:84:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:90:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:99:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:107:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:116:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:122:12 FlCat::fl_n");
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

pub fn flow_dog_impl_file() {
    let _a = p("fixture.rs:140:8 flow_dog_impl_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_dog_impl_pkg() {
    let _a = p("fixture.rs:147:8 flow_dog_impl_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_dog_impl_closure() {
    let _a = p("fixture.rs:154:8 flow_dog_impl_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:157:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:162:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:171:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:179:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:188:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:194:16 FlCat::fl_n");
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
        let _a = p("fixture.rs:222:8 CtxImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:227:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:236:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:244:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:253:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:259:16 FlCat::fl_n");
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
    let _a = p("fixture.rs:278:8 flow_dog_impl_iface");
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
        let _a = p("fixture.rs:291:8 CtxBoxE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:296:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:305:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:313:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:322:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:328:16 FlCat::fl_n");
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
    let _a = p("fixture.rs:347:8 flow_dog_impl_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:356:8 ctx_elem_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:361:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:370:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:378:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:387:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:393:12 FlCat::fl_n");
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
    let _a = p("fixture.rs:411:8 flow_dog_impl_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:419:8 ctx_out_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:424:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:433:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:441:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:450:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:456:12 FlCat::fl_n");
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
    let _a = p("fixture.rs:474:8 flow_dog_impl_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:483:8 ctx_call_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:488:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:497:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:505:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:514:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:520:12 FlCat::fl_n");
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
    let _a = p("fixture.rs:538:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:545:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:552:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:558:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:567:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:575:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:584:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:590:12 FlCat::fl_n");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:608:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:615:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:622:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:625:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:630:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:639:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:647:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:656:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:662:16 FlCat::fl_n");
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
        let _a = p("fixture.rs:690:8 CtxImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:695:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:704:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:712:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:721:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:727:16 FlCat::fl_n");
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
    let _a = p("fixture.rs:746:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:759:8 CtxBoxC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:764:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:773:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:781:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:790:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:796:16 FlCat::fl_n");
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
    let _a = p("fixture.rs:815:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:824:8 ctx_elem_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:829:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:838:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:846:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:855:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:861:12 FlCat::fl_n");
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
    let _a = p("fixture.rs:879:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:887:8 ctx_out_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 { fn fl_bump(self) -> i64 { self + 1 } }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:892:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 { fn fl_dbl(self) -> i64 { self * 2 } }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:901:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:909:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:918:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:924:12 FlCat::fl_n");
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
    let _a = p("fixture.rs:942:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
