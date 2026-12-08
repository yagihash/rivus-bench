use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:17:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:27:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:33:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:38:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = 30;
    let r = fl_both(&dog);
    r
}

pub fn flow_first_bound_call() {
    let _a = p("fixture.rs:52:8 flow_first_bound_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_first_bound_generic() {
    let _a = p("fixture.rs:59:8 flow_first_bound_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:66:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:72:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:82:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:88:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:93:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = 30;
    let r = fl_both(&dog);
    r
}

pub fn flow_first_bound_closure() {
    let _a = p("fixture.rs:107:8 flow_first_bound_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:110:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:115:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:125:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:131:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:136:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let dog = FlDog { v: a, w: b };
        let u: i64 = 30;
        let r = fl_both(&dog);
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
        let _a = p("fixture.rs:160:8 CtxImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:165:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:175:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:181:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:186:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let dog = FlDog { v: a, w: b };
        let u: i64 = 30;
        let r = fl_both(&dog);
        r
    }
}

pub fn flow_first_bound_iface() {
    let _a = p("fixture.rs:201:8 flow_first_bound_iface");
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
        let _a = p("fixture.rs:214:8 CtxBoxE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:219:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:229:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:235:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:240:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let dog = FlDog { v: a, w: b };
        let u: i64 = 30;
        let r = fl_both(&dog);
        self.f = r;
    }
}

pub fn flow_first_bound_field() {
    let _a = p("fixture.rs:255:8 flow_first_bound_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:264:8 ctx_elem_e");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:269:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:279:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:285:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:290:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = 30;
    let r = fl_both(&dog);
    [r]
}

pub fn flow_first_bound_elem() {
    let _a = p("fixture.rs:304:8 flow_first_bound_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:312:8 ctx_out_e");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:317:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:327:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:333:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:338:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = 30;
    let r = fl_both(&dog);
    *ctx_o = r;
}

pub fn flow_first_bound_ref() {
    let _a = p("fixture.rs:352:8 flow_first_bound_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:361:8 ctx_call_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:366:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:376:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:382:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:387:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = ctx_src;
    let r = fl_both(&dog);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:401:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:408:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:415:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:421:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:431:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:437:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:442:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = ctx_src;
    let r = fl_both(&dog);
    r
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:456:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:459:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:464:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:474:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:480:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:485:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let dog = FlDog { v: a, w: b };
        let u: i64 = ctx_src;
        let r = fl_both(&dog);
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
        let _a = p("fixture.rs:509:8 CtxImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:514:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:524:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:530:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:535:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let dog = FlDog { v: a, w: b };
        let u: i64 = ctx_src;
        let r = fl_both(&dog);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:550:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:563:8 CtxBoxC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:568:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:578:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:584:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:589:12 fl_both");
            let a = x.fl_n();
            let b = x.fl_l();
            a.fl_mix(b)
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let dog = FlDog { v: a, w: b };
        let u: i64 = ctx_src;
        let r = fl_both(&dog);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:604:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:613:8 ctx_elem_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:618:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:628:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:634:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:639:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = ctx_src;
    let r = fl_both(&dog);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:653:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:661:8 ctx_out_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:666:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:676:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:682:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:687:8 fl_both");
        let a = x.fl_n();
        let b = x.fl_l();
        a.fl_mix(b)
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let dog = FlDog { v: a, w: b };
    let u: i64 = ctx_src;
    let r = fl_both(&dog);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:701:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
