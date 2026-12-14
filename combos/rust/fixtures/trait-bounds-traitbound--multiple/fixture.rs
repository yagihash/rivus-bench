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
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:19:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:25:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:35:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:41:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:46:8 fl_both");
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
    let _a = p("fixture.rs:60:8 flow_first_bound_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_first_bound_generic() {
    let _a = p("fixture.rs:66:8 flow_first_bound_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:72:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:77:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:83:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:93:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:99:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:104:8 fl_both");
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
    let _a = p("fixture.rs:118:8 flow_first_bound_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_first_bound_pkg() {
    let _a = p("fixture.rs:124:8 flow_first_bound_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_first_bound_closure() {
    let _a = p("fixture.rs:130:8 flow_first_bound_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:133:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:137:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:143:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:153:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:159:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:164:12 fl_both");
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
        let _a = p("fixture.rs:187:8 CtxImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:191:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:197:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:207:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:213:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:218:12 fl_both");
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
    let _a = p("fixture.rs:233:8 flow_first_bound_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_first_bound_field() {
    let _a = p("fixture.rs:244:8 flow_first_bound_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:252:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:258:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:268:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:274:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:279:8 fl_both");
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
    let _a = p("fixture.rs:293:8 flow_first_bound_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:300:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:306:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:316:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:322:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:327:8 fl_both");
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
    let _a = p("fixture.rs:341:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_first_bound_ref() {
    let _a = p("fixture.rs:346:8 flow_first_bound_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:354:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:360:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:370:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:376:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:381:8 fl_both");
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
    let _a = p("fixture.rs:395:8 ctx_call_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:399:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:405:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:415:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:421:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:426:8 fl_both");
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
    let _a = p("fixture.rs:440:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:446:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:452:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:457:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:463:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:473:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:479:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:484:8 fl_both");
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
    let _a = p("fixture.rs:498:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:504:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:510:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:513:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:517:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:523:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:533:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:539:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:544:12 fl_both");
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
        let _a = p("fixture.rs:567:8 CtxImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:571:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:577:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:587:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:593:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:598:12 fl_both");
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
    let _a = p("fixture.rs:613:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:624:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:632:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:638:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:648:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:654:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:659:8 fl_both");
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
    let _a = p("fixture.rs:673:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:680:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:686:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:696:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:702:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:707:8 fl_both");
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
    let _a = p("fixture.rs:721:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:726:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:734:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:740:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:750:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:756:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:761:8 fl_both");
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
    let _a = p("fixture.rs:775:8 ctx_call_se");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:779:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:785:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:795:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:801:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:806:8 fl_both");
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
    let _a = p("fixture.rs:820:8 flow_first_bound_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_first_bound_string_generic() {
    let _a = p("fixture.rs:826:8 flow_first_bound_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:832:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:837:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:843:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:853:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:859:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:864:8 fl_both");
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
    let _a = p("fixture.rs:878:8 flow_first_bound_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_first_bound_string_pkg() {
    let _a = p("fixture.rs:884:8 flow_first_bound_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_first_bound_string_closure() {
    let _a = p("fixture.rs:890:8 flow_first_bound_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:893:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:897:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:903:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:913:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:919:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:924:12 fl_both");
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
        let _a = p("fixture.rs:947:8 CtxImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:951:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:957:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:967:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:973:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:978:12 fl_both");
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
    let _a = p("fixture.rs:993:8 flow_first_bound_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_first_bound_string_field() {
    let _a = p("fixture.rs:1004:8 flow_first_bound_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1012:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1018:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1028:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1034:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1039:8 fl_both");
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
    let _a = p("fixture.rs:1053:8 flow_first_bound_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1060:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1066:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1076:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1082:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1087:8 fl_both");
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
    let _a = p("fixture.rs:1101:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_first_bound_string_ref() {
    let _a = p("fixture.rs:1106:8 flow_first_bound_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1114:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1120:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1130:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1136:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1141:8 fl_both");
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
    let _a = p("fixture.rs:1155:8 ctx_call_sc");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1159:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1165:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1175:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1181:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1186:8 fl_both");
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
    let _a = p("fixture.rs:1200:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1206:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1212:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1217:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1223:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1233:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1239:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1244:8 fl_both");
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
    let _a = p("fixture.rs:1258:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1264:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1270:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1273:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1277:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1283:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1293:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1299:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1304:12 fl_both");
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
        let _a = p("fixture.rs:1327:8 CtxImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1331:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1337:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1347:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1353:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1358:12 fl_both");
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
    let _a = p("fixture.rs:1373:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1384:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1392:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1398:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1408:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1414:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1419:8 fl_both");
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
    let _a = p("fixture.rs:1433:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1440:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1446:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1456:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1462:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1467:8 fl_both");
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
    let _a = p("fixture.rs:1481:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1486:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:1494:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:1500:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    
    trait FlN<T> { fn fl_n(&self) -> T; }
    trait FlLoud<T> { fn fl_l(&self) -> T; }
    struct FlDog<T> { v: T, w: T }
    impl<T: Clone> FlN<T> for FlDog<T> {
        fn fl_n(&self) -> T {
            let _a = p("fixture.rs:1510:12 FlDog::fl_n");
            self.v.clone()
        }
    }
    impl<T: Clone> FlLoud<T> for FlDog<T> {
        fn fl_l(&self) -> T {
            let _a = p("fixture.rs:1516:12 FlDog::fl_l");
            self.w.clone()
        }
    }
    fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
        let _a = p("fixture.rs:1521:8 fl_both");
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
    let _a = p("fixture.rs:1535:8 flow_first_bound_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1541:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1553:8 CtxBoundImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1557:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1563:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1573:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1579:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1584:12 fl_both");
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
    let _a = p("fixture.rs:1599:8 flow_first_bound_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1605:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1617:8 CtxImplArgImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1621:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1627:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1637:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1643:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1648:12 fl_both");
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
    let _a = p("fixture.rs:1663:8 flow_first_bound_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1670:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1682:8 CtxMakeImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1686:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1692:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1702:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1708:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1713:12 fl_both");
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
    let _a = p("fixture.rs:1728:8 flow_first_bound_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1734:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1746:8 CtxDynImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1750:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1756:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1766:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1772:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1777:12 fl_both");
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
    let _a = p("fixture.rs:1792:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1798:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1810:8 CtxBoundImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1814:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1820:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1830:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1836:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1841:12 fl_both");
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
    let _a = p("fixture.rs:1856:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1862:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1874:8 CtxImplArgImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1878:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1884:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1894:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1900:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1905:12 fl_both");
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
    let _a = p("fixture.rs:1920:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1927:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1939:8 CtxMakeImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1943:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1949:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:1959:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:1965:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:1970:12 fl_both");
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
    let _a = p("fixture.rs:1985:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1991:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:2003:8 CtxDynImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2007:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2013:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2023:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2029:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2034:12 fl_both");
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
    let _a = p("fixture.rs:2049:8 flow_first_bound_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:2055:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2067:8 CtxBoundImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2071:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2077:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2087:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2093:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2098:12 fl_both");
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
    let _a = p("fixture.rs:2113:8 flow_first_bound_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:2119:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2131:8 CtxImplArgImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2135:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2141:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2151:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2157:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2162:12 fl_both");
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
    let _a = p("fixture.rs:2177:8 flow_first_bound_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:2184:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2196:8 CtxMakeImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2200:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2206:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2216:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2222:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2227:12 fl_both");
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
    let _a = p("fixture.rs:2242:8 flow_first_bound_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:2248:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2260:8 CtxDynImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2264:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2270:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2280:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2286:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2291:12 fl_both");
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
    let _a = p("fixture.rs:2306:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:2312:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2324:8 CtxBoundImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2328:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2334:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2344:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2350:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2355:12 fl_both");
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
    let _a = p("fixture.rs:2370:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:2376:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2388:8 CtxImplArgImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2392:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2398:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2408:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2414:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2419:12 fl_both");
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
    let _a = p("fixture.rs:2434:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:2441:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2453:8 CtxMakeImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2457:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2463:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2473:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2479:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2484:12 fl_both");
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
    let _a = p("fixture.rs:2499:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:2505:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:2517:8 CtxDynImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:2521:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:2527:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:2537:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:2543:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:2548:12 fl_both");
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
