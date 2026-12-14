use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

pub fn ctx_thread_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_thread_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:16:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:22:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:30:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:36:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:44:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:53:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:59:12 FlCat::fl_n");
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

pub fn flow_dog_impl_thread() {
    let _a = p("fixture.rs:77:8 flow_dog_impl_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:80:36 closure");
        ctx_thread_e(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:89:8 ctx_mpsc_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:93:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:99:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:107:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:113:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:121:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:130:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:136:12 FlCat::fl_n");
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

pub fn flow_dog_impl_mpsc() {
    let _a = p("fixture.rs:154:8 flow_dog_impl_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:160:36 closure");
        let ctx_v = ctx_mpsc_e(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_scope_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:173:8 ctx_scope_e");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:177:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:183:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:191:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:197:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:205:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:214:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:220:12 FlCat::fl_n");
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

pub fn flow_dog_impl_scope() {
    let _a = p("fixture.rs:238:8 flow_dog_impl_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:241:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:243:29 closure");
            ctx_scope_e(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}

pub fn ctx_thread_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:253:8 ctx_thread_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:257:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:263:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:271:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:277:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:285:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:294:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:300:12 FlCat::fl_n");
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

pub fn ctrl_1_thread() {
    let _a = p("fixture.rs:318:8 ctrl_1_thread");
    let ctx_s = source();
    let ctx_h = std::thread::spawn(move || -> i64 {
        let _a = p("fixture.rs:321:36 closure");
        ctx_thread_c(ctx_s)
    });
    let ctx_j = ctx_h.join();
    let ctx_r = ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_mpsc_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:330:8 ctx_mpsc_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:334:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:340:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:348:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:354:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:362:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:371:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:377:12 FlCat::fl_n");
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

pub fn ctrl_1_mpsc() {
    let _a = p("fixture.rs:395:8 ctrl_1_mpsc");
    let ctx_s = source();
    let ctx_ch = std::sync::mpsc::channel::<i64>();
    let ctx_tx = ctx_ch.0;
    let ctx_rx = ctx_ch.1;
    let ctx_h = std::thread::spawn(move || {
        let _a = p("fixture.rs:401:36 closure");
        let ctx_v = ctx_mpsc_c(ctx_s);
        let ctx_sent = ctx_tx.send(ctx_v);
        ctx_sent.unwrap();
    });
    let ctx_got = ctx_rx.recv();
    let ctx_r = ctx_got.unwrap();
    let ctx_j = ctx_h.join();
    ctx_j.unwrap();
    sink(ctx_r);
}

pub fn ctx_scope_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:414:8 ctx_scope_c");
    trait FlBump { fn fl_bump(self) -> Self; }
    impl FlBump for i64 {
        fn fl_bump(self) -> i64 {
            let _a = p("fixture.rs:418:12 FlBump::fl_bump");
            self + 1
        }
    }
    impl FlBump for String {
        fn fl_bump(mut self) -> String {
            let _a = p("fixture.rs:424:12 FlBump::fl_bump");
            self.push('1');
            self
        }
    }
    trait FlDbl { fn fl_dbl(self) -> Self; }
    impl FlDbl for i64 {
        fn fl_dbl(self) -> i64 {
            let _a = p("fixture.rs:432:12 FlDbl::fl_dbl");
            self * 2
        }
    }
    impl FlDbl for String {
        fn fl_dbl(self) -> String {
            let _a = p("fixture.rs:438:12 FlDbl::fl_dbl");
            format!("{}{}", self, self)
        }
    }
    
    trait FlN<T: FlDbl> {
        fn fl_n(&self) -> T;
        fn fl_dbl(&self) -> T {
            let _a = p("fixture.rs:446:12 FlN::fl_dbl");
            let v = self.fl_n();
            v.fl_dbl()
        }
    }
    struct FlDog<T> { v: T }
    struct FlCat<T> { v: T }
    impl<T: Clone + FlDbl> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:455:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone + FlDbl + FlBump> FlN<T> for FlCat<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:461:12 FlCat::fl_n");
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

pub fn ctrl_1_scope() {
    let _a = p("fixture.rs:479:8 ctrl_1_scope");
    let ctx_s = source();
    let ctx_r = std::thread::scope(|s| -> i64 {
        let _a = p("fixture.rs:482:37 closure");
        let ctx_h = s.spawn(|| -> i64 {
            let _a = p("fixture.rs:484:29 closure");
            ctx_scope_c(ctx_s)
        });
        let ctx_j = ctx_h.join();
        ctx_j.unwrap()
    });
    sink(ctx_r);
}
