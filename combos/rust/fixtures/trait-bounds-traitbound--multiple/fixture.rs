use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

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

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:705:8 ctx_call_se");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:710:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:720:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:726:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:731:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let dog = FlDog { v: a, w: b };
    let u: String = "c30".to_string();
    let r = fl_both(&dog);
    sink_string(r);
}

pub fn flow_first_bound_string_call() {
    let _a = p("fixture.rs:745:8 flow_first_bound_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_first_bound_string_generic() {
    let _a = p("fixture.rs:751:8 flow_first_bound_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:757:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:763:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:773:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:779:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:784:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let dog = FlDog { v: a, w: b };
    let u: String = "c30".to_string();
    let r = fl_both(&dog);
    sink_string(r);
}

pub fn flow_first_bound_string_file() {
    let _a = p("fixture.rs:798:8 flow_first_bound_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_first_bound_string_pkg() {
    let _a = p("fixture.rs:804:8 flow_first_bound_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_first_bound_string_closure() {
    let _a = p("fixture.rs:810:8 flow_first_bound_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:813:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:818:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:828:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:834:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:839:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let dog = FlDog { v: a, w: b };
        let u: String = "c30".to_string();
        let r = fl_both(&dog);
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
        let _a = p("fixture.rs:862:8 CtxImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:867:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:877:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:883:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:888:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let dog = FlDog { v: a, w: b };
        let u: String = "c30".to_string();
        let r = fl_both(&dog);
        sink_string(r);
    }
}

pub fn flow_first_bound_string_iface() {
    let _a = p("fixture.rs:903:8 flow_first_bound_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_first_bound_string_field() {
    let _a = p("fixture.rs:914:8 flow_first_bound_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:923:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:933:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:939:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:944:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let dog = FlDog { v: a, w: b };
    let u: String = "c30".to_string();
    let r = fl_both(&dog);
    sink_string(r);
}

pub fn flow_first_bound_string_elem() {
    let _a = p("fixture.rs:958:8 flow_first_bound_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:966:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:976:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:982:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:987:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let dog = FlDog { v: a, w: b };
    let u: String = "c30".to_string();
    let r = fl_both(&dog);
    sink_string(r);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1001:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_first_bound_string_ref() {
    let _a = p("fixture.rs:1006:8 flow_first_bound_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1015:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1025:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1031:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1036:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let dog = FlDog { v: a, w: b };
    let u: String = "c30".to_string();
    let r = fl_both(&dog);
    sink_string(r);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:1050:8 ctx_call_sc");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1055:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1065:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1071:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1076:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let dog = FlDog { v: a, w: b };
    let u: String = ctx_src;
    let r = fl_both(&dog);
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1090:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1096:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1102:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1108:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1118:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1124:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1129:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let dog = FlDog { v: a, w: b };
    let u: String = ctx_src;
    let r = fl_both(&dog);
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1143:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1149:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1155:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1158:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1163:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1173:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1179:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1184:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let dog = FlDog { v: a, w: b };
        let u: String = ctx_src;
        let r = fl_both(&dog);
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
        let _a = p("fixture.rs:1207:8 CtxImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1212:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1222:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1228:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1233:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let dog = FlDog { v: a, w: b };
        let u: String = ctx_src;
        let r = fl_both(&dog);
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1248:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1259:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1268:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1278:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1284:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1289:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let dog = FlDog { v: a, w: b };
    let u: String = ctx_src;
    let r = fl_both(&dog);
    sink_string(r);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1303:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1311:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1321:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1327:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1332:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let dog = FlDog { v: a, w: b };
    let u: String = ctx_src;
    let r = fl_both(&dog);
    sink_string(r);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1346:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1351:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1360:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1370:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1376:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1381:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let dog = FlDog { v: a, w: b };
    let u: String = ctx_src;
    let r = fl_both(&dog);
    sink_string(r);
}

pub fn flow_first_bound_bound() {
    let _a = p("fixture.rs:1395:8 flow_first_bound_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1401:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1413:8 CtxBoundImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1418:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1428:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1434:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1439:12 fl_both");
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

pub fn flow_first_bound_impl_arg() {
    let _a = p("fixture.rs:1454:8 flow_first_bound_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1460:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1472:8 CtxImplArgImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1477:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1487:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1493:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1498:12 fl_both");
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

pub fn flow_first_bound_impl_ret() {
    let _a = p("fixture.rs:1513:8 flow_first_bound_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1520:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1532:8 CtxMakeImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1537:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1547:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1553:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1558:12 fl_both");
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

pub fn flow_first_bound_bound_dyn() {
    let _a = p("fixture.rs:1573:8 flow_first_bound_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1579:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1591:8 CtxDynImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1596:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1606:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1612:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1617:12 fl_both");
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

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1632:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1638:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1650:8 CtxBoundImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1655:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1665:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1671:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1676:12 fl_both");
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

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1691:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1697:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1709:8 CtxImplArgImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1714:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1724:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1730:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1735:12 fl_both");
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

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1750:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1757:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1769:8 CtxMakeImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1774:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1784:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1790:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1795:12 fl_both");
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

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1810:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1816:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1828:8 CtxDynImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1833:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1843:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1849:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1854:12 fl_both");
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

pub fn flow_first_bound_string_bound() {
    let _a = p("fixture.rs:1869:8 flow_first_bound_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1875:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1887:8 CtxBoundImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1892:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1902:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1908:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1913:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let dog = FlDog { v: a, w: b };
        let u: String = "c30".to_string();
        let r = fl_both(&dog);
        sink_string(r);
    }
}

pub fn flow_first_bound_string_impl_arg() {
    let _a = p("fixture.rs:1928:8 flow_first_bound_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1934:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1946:8 CtxImplArgImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1951:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1961:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1967:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1972:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let dog = FlDog { v: a, w: b };
        let u: String = "c30".to_string();
        let r = fl_both(&dog);
        sink_string(r);
    }
}

pub fn flow_first_bound_string_impl_ret() {
    let _a = p("fixture.rs:1987:8 flow_first_bound_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1994:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2006:8 CtxMakeImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2011:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2021:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2027:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2032:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let dog = FlDog { v: a, w: b };
        let u: String = "c30".to_string();
        let r = fl_both(&dog);
        sink_string(r);
    }
}

pub fn flow_first_bound_string_bound_dyn() {
    let _a = p("fixture.rs:2047:8 flow_first_bound_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:2053:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2065:8 CtxDynImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2070:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2080:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2086:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2091:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let dog = FlDog { v: a, w: b };
        let u: String = "c30".to_string();
        let r = fl_both(&dog);
        sink_string(r);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:2106:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:2112:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2124:8 CtxBoundImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2129:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2139:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2145:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2150:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let dog = FlDog { v: a, w: b };
        let u: String = ctx_src;
        let r = fl_both(&dog);
        sink_string(r);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:2165:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:2171:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2183:8 CtxImplArgImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2188:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2198:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2204:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2209:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let dog = FlDog { v: a, w: b };
        let u: String = ctx_src;
        let r = fl_both(&dog);
        sink_string(r);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:2224:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:2231:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2243:8 CtxMakeImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2248:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2258:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2264:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2269:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let dog = FlDog { v: a, w: b };
        let u: String = ctx_src;
        let r = fl_both(&dog);
        sink_string(r);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:2284:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:2290:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2302:8 CtxDynImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2307:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2317:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2323:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2328:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let dog = FlDog { v: a, w: b };
        let u: String = ctx_src;
        let r = fl_both(&dog);
        sink_string(r);
    }
}
