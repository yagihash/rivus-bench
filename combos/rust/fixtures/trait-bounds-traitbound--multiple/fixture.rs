use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:15:8 ctx_call_e");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:20:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:30:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:36:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:41:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = 30;
    let r = fl_both(&dog);
    sink(r);
}

pub fn flow_first_bound_call() {
    let _a = p("fixture.rs:55:8 flow_first_bound_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_first_bound_generic() {
    let _a = p("fixture.rs:61:8 flow_first_bound_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:67:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:73:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:83:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:89:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:94:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = 30;
    let r = fl_both(&dog);
    sink(r);
}

pub fn flow_first_bound_file() {
    let _a = p("fixture.rs:108:8 flow_first_bound_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_first_bound_pkg() {
    let _a = p("fixture.rs:114:8 flow_first_bound_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_first_bound_closure() {
    let _a = p("fixture.rs:120:8 flow_first_bound_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:123:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:128:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:138:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:144:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:149:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let dog = FlDog { v: a, w: b };
        let u: i64 = 30;
        let r = fl_both(&dog);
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
        let _a = p("fixture.rs:172:8 CtxImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:177:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:187:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:193:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:198:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let dog = FlDog { v: a, w: b };
        let u: i64 = 30;
        let r = fl_both(&dog);
        sink(r);
    }
}

pub fn flow_first_bound_iface() {
    let _a = p("fixture.rs:213:8 flow_first_bound_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_first_bound_field() {
    let _a = p("fixture.rs:224:8 flow_first_bound_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:233:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:243:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:249:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:254:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = 30;
    let r = fl_both(&dog);
    sink(r);
}

pub fn flow_first_bound_elem() {
    let _a = p("fixture.rs:268:8 flow_first_bound_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:276:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:286:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:292:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:297:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = 30;
    let r = fl_both(&dog);
    sink(r);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:311:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_first_bound_ref() {
    let _a = p("fixture.rs:316:8 flow_first_bound_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:325:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:335:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:341:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:346:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = 30;
    let r = fl_both(&dog);
    sink(r);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:360:8 ctx_call_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:365:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:375:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:381:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:386:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = ctx_src;
    let r = fl_both(&dog);
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:400:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:406:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:412:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:418:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:428:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:434:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:439:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = ctx_src;
    let r = fl_both(&dog);
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:453:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:459:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:465:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:468:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:473:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:483:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:489:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:494:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let dog = FlDog { v: a, w: b };
        let u: i64 = ctx_src;
        let r = fl_both(&dog);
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
        let _a = p("fixture.rs:517:8 CtxImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:522:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:532:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:538:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:543:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let dog = FlDog { v: a, w: b };
        let u: i64 = ctx_src;
        let r = fl_both(&dog);
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:558:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:569:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:578:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:588:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:594:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:599:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = ctx_src;
    let r = fl_both(&dog);
    sink(r);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:613:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:621:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:631:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:637:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:642:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = ctx_src;
    let r = fl_both(&dog);
    sink(r);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:656:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:661:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:670:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:680:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:686:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:691:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = ctx_src;
    let r = fl_both(&dog);
    sink(r);
}
