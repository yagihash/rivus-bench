use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:19:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:25:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:33:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:39:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:47:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:56:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:62:12 FlCat::fl_n");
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
    sink(r);
}

pub fn flow_dog_impl_call() {
    let _a = p("fixture.rs:80:8 flow_dog_impl_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_dog_impl_generic() {
    let _a = p("fixture.rs:86:8 flow_dog_impl_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:92:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:97:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:103:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:111:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:117:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:125:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:134:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:140:12 FlCat::fl_n");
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
    sink(r);
}

pub fn flow_dog_impl_file() {
    let _a = p("fixture.rs:158:8 flow_dog_impl_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_dog_impl_pkg() {
    let _a = p("fixture.rs:164:8 flow_dog_impl_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_dog_impl_closure() {
    let _a = p("fixture.rs:170:8 flow_dog_impl_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:173:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:177:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:183:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:191:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:197:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:205:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:214:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:220:16 FlCat::fl_n");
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
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:247:8 CtxImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:251:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:257:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:265:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:271:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:279:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:288:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:294:16 FlCat::fl_n");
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
        sink(r);
    }
}

pub fn flow_dog_impl_iface() {
    let _a = p("fixture.rs:313:8 flow_dog_impl_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_dog_impl_field() {
    let _a = p("fixture.rs:324:8 flow_dog_impl_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:332:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:338:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:346:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:352:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:360:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:369:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:375:12 FlCat::fl_n");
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
    sink(r);
}

pub fn flow_dog_impl_elem() {
    let _a = p("fixture.rs:393:8 flow_dog_impl_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:400:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:406:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:414:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:420:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:428:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:437:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:443:12 FlCat::fl_n");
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
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:461:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_dog_impl_ref() {
    let _a = p("fixture.rs:466:8 flow_dog_impl_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:474:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:480:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:488:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:494:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:502:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:511:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:517:12 FlCat::fl_n");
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
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:535:8 ctx_call_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:539:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:545:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:553:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:559:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:567:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:576:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:582:12 FlCat::fl_n");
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
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:600:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:606:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:612:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:617:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:623:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:631:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:637:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:645:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:654:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:660:12 FlCat::fl_n");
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
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:678:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:684:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:690:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:693:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:697:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:703:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:711:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:717:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:725:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:734:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:740:16 FlCat::fl_n");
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
        sink(r);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:767:8 CtxImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:771:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:777:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:785:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:791:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:799:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:808:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:814:16 FlCat::fl_n");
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
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:833:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:844:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:852:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:858:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:866:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:872:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:880:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:889:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:895:12 FlCat::fl_n");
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
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:913:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:920:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:926:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:934:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:940:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:948:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:957:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:963:12 FlCat::fl_n");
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
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:981:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:986:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:994:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1000:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1008:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1014:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:1022:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1031:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1037:12 FlCat::fl_n");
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
    sink(r);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:1055:8 ctx_call_se");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1059:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1065:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1073:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1079:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:1087:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1096:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1102:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

pub fn flow_dog_impl_string_call() {
    let _a = p("fixture.rs:1120:8 flow_dog_impl_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_dog_impl_string_generic() {
    let _a = p("fixture.rs:1126:8 flow_dog_impl_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1132:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1137:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1143:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1151:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1157:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:1165:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1174:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1180:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

pub fn flow_dog_impl_string_file() {
    let _a = p("fixture.rs:1198:8 flow_dog_impl_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_dog_impl_string_pkg() {
    let _a = p("fixture.rs:1204:8 flow_dog_impl_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_dog_impl_string_closure() {
    let _a = p("fixture.rs:1210:8 flow_dog_impl_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1213:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1217:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1223:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1231:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1237:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:1245:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1254:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1260:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let cat = FlCat { v: "c20".to_string() };
        let u: String = "c30".to_string();
        let o: Box<dyn FlN<String> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1287:8 CtxImplSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1291:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1297:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1305:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1311:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:1319:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1328:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1334:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let cat = FlCat { v: "c20".to_string() };
        let u: String = "c30".to_string();
        let o: Box<dyn FlN<String> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        sink_string(r);
    }
}

pub fn flow_dog_impl_string_iface() {
    let _a = p("fixture.rs:1353:8 flow_dog_impl_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_dog_impl_string_field() {
    let _a = p("fixture.rs:1364:8 flow_dog_impl_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1372:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1378:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1386:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1392:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:1400:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1409:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1415:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

pub fn flow_dog_impl_string_elem() {
    let _a = p("fixture.rs:1433:8 flow_dog_impl_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1440:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1446:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1454:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1460:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:1468:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1477:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1483:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1501:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_dog_impl_string_ref() {
    let _a = p("fixture.rs:1506:8 flow_dog_impl_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1514:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1520:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1528:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1534:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:1542:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1551:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1557:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: ctx_src };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = "c30".to_string();
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:1575:8 ctx_call_sc");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1579:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1585:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1593:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1599:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:1607:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1616:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1622:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = ctx_src;
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1640:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1646:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1652:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1657:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1663:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1671:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1677:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:1685:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1694:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1700:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = ctx_src;
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1718:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1724:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1730:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1733:18 closure");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1737:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1743:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1751:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1757:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:1765:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1774:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1780:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: "c10".to_string() };
        let cat = FlCat { v: "c20".to_string() };
        let u: String = ctx_src;
        let o: Box<dyn FlN<String> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        sink_string(r);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1807:8 CtxImplSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:1811:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:1817:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:1825:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:1831:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:1839:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1848:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1854:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: "c10".to_string() };
        let cat = FlCat { v: "c20".to_string() };
        let u: String = ctx_src;
        let o: Box<dyn FlN<String> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1873:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1884:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1892:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1898:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1906:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1912:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:1920:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1929:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1935:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = ctx_src;
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1953:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:1960:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:1966:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:1974:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:1980:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:1988:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1997:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:2003:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = ctx_src;
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:2021:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:2026:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:2034:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:2040:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:2048:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:2054:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:2062:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:2071:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:2077:12 FlCat::fl_n");
            let v = self.v.clone();
            v.fl_bump()
        }
    }
    let dog = FlDog { v: "c10".to_string() };
    let cat = FlCat { v: "c20".to_string() };
    let u: String = ctx_src;
    let o: Box<dyn FlN<String> + Send> = if d() {
        Box::new(dog)
    } else {
        Box::new(cat)
    };
    let r = o.fl_n();
    sink_string(r);
}

pub fn flow_dog_impl_bound() {
    let _a = p("fixture.rs:2095:8 flow_dog_impl_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:2101:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2113:8 CtxBoundImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2117:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2123:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2131:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2137:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:2145:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2154:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2160:16 FlCat::fl_n");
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
        sink(r);
    }
}

pub fn flow_dog_impl_impl_arg() {
    let _a = p("fixture.rs:2179:8 flow_dog_impl_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:2185:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2197:8 CtxImplArgImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2201:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2207:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2215:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2221:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:2229:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2238:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2244:16 FlCat::fl_n");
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
        sink(r);
    }
}

pub fn flow_dog_impl_impl_ret() {
    let _a = p("fixture.rs:2263:8 flow_dog_impl_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:2270:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2282:8 CtxMakeImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2286:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2292:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2300:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2306:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:2314:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2323:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2329:16 FlCat::fl_n");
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
        sink(r);
    }
}

pub fn flow_dog_impl_bound_dyn() {
    let _a = p("fixture.rs:2348:8 flow_dog_impl_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:2354:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2366:8 CtxDynImplE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2370:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2376:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2384:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2390:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:2398:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2407:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2413:16 FlCat::fl_n");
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
        sink(r);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:2432:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:2438:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2450:8 CtxBoundImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2454:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2460:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2468:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2474:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:2482:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2491:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2497:16 FlCat::fl_n");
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
        sink(r);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:2516:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:2522:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2534:8 CtxImplArgImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2538:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2544:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2552:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2558:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:2566:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2575:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2581:16 FlCat::fl_n");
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
        sink(r);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:2600:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:2607:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2619:8 CtxMakeImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2623:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2629:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2637:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2643:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:2651:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2660:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2666:16 FlCat::fl_n");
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
        sink(r);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:2685:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:2691:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2703:8 CtxDynImplC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2707:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2713:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2721:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2727:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:2735:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2744:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2750:16 FlCat::fl_n");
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
        sink(r);
    }
}

pub fn flow_dog_impl_string_bound() {
    let _a = p("fixture.rs:2769:8 flow_dog_impl_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:2775:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2787:8 CtxBoundImplSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2791:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2797:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2805:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2811:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:2819:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2828:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2834:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let cat = FlCat { v: "c20".to_string() };
        let u: String = "c30".to_string();
        let o: Box<dyn FlN<String> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        sink_string(r);
    }
}

pub fn flow_dog_impl_string_impl_arg() {
    let _a = p("fixture.rs:2853:8 flow_dog_impl_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:2859:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2871:8 CtxImplArgImplSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2875:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2881:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2889:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2895:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:2903:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2912:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2918:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let cat = FlCat { v: "c20".to_string() };
        let u: String = "c30".to_string();
        let o: Box<dyn FlN<String> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        sink_string(r);
    }
}

pub fn flow_dog_impl_string_impl_ret() {
    let _a = p("fixture.rs:2937:8 flow_dog_impl_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:2944:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2956:8 CtxMakeImplSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:2960:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:2966:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:2974:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:2980:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:2988:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2997:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:3003:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let cat = FlCat { v: "c20".to_string() };
        let u: String = "c30".to_string();
        let o: Box<dyn FlN<String> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        sink_string(r);
    }
}

pub fn flow_dog_impl_string_bound_dyn() {
    let _a = p("fixture.rs:3022:8 flow_dog_impl_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:3028:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:3040:8 CtxDynImplSE::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:3044:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:3050:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:3058:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:3064:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:3072:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:3081:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:3087:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: ctx_src };
        let cat = FlCat { v: "c20".to_string() };
        let u: String = "c30".to_string();
        let o: Box<dyn FlN<String> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        sink_string(r);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:3106:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:3112:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:3124:8 CtxBoundImplSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:3128:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:3134:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:3142:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:3148:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:3156:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:3165:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:3171:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: "c10".to_string() };
        let cat = FlCat { v: "c20".to_string() };
        let u: String = ctx_src;
        let o: Box<dyn FlN<String> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        sink_string(r);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:3190:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:3196:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:3208:8 CtxImplArgImplSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:3212:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:3218:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:3226:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:3232:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:3240:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:3249:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:3255:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: "c10".to_string() };
        let cat = FlCat { v: "c20".to_string() };
        let u: String = ctx_src;
        let o: Box<dyn FlN<String> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        sink_string(r);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:3274:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:3281:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:3293:8 CtxMakeImplSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:3297:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:3303:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:3311:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:3317:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:3325:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:3334:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:3340:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: "c10".to_string() };
        let cat = FlCat { v: "c20".to_string() };
        let u: String = ctx_src;
        let o: Box<dyn FlN<String> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        sink_string(r);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:3359:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:3365:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:3377:8 CtxDynImplSC::run");
        trait FlBump { fn fl_bump(self) -> Self; }
        impl FlBump for i64 {
            fn fl_bump(self) -> i64 {
                let _a = p("fixture.rs:3381:16 FlBump::fl_bump");
                self + 1
            }
        }
        impl FlBump for String {
            fn fl_bump(mut self) -> String {
                let _a = p("fixture.rs:3387:16 FlBump::fl_bump");
                self.push('1');
                self
            }
        }
        trait FlDbl { fn fl_dbl(self) -> Self; }
        impl FlDbl for i64 {
            fn fl_dbl(self) -> i64 {
                let _a = p("fixture.rs:3395:16 FlDbl::fl_dbl");
                self * 2
            }
        }
        impl FlDbl for String {
            fn fl_dbl(self) -> String {
                let _a = p("fixture.rs:3401:16 FlDbl::fl_dbl");
                format!("{}{}", self, self)
            }
        }
        
        trait FlN<T: FlDbl> {
            fn fl_n(&self) -> T;
            fn fl_dbl(&self) -> T {
                let _a = p("fixture.rs:3409:16 FlN::fl_dbl");
                let v = self.fl_n();
                v.fl_dbl()
            }
        }
        struct FlDog<T> { v: T }
        struct FlCat<T> { v: T }
        impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:3418:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:3424:16 FlCat::fl_n");
                let v = self.v.clone();
                v.fl_bump()
            }
        }
        let dog = FlDog { v: "c10".to_string() };
        let cat = FlCat { v: "c20".to_string() };
        let u: String = ctx_src;
        let o: Box<dyn FlN<String> + Send> = if d() {
            Box::new(dog)
        } else {
            Box::new(cat)
        };
        let r = o.fl_n();
        sink_string(r);
    }
}
