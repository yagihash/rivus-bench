use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_first_bound_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_first_bound_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:17:34 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:21:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:27:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:37:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:43:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:48:12 fl_both");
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
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:71:8 CtxObjE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:75:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:81:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:91:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:97:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:102:12 fl_both");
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

pub fn flow_first_bound_any_method() {
    let _a = p("fixture.rs:117:8 flow_first_bound_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:128:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:131:34 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:135:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:141:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:151:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:157:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:162:12 fl_both");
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
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:185:8 CtxObjC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:189:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:195:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:205:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:211:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:216:12 fl_both");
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

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:231:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_first_bound_string_any_downcast() {
    let _a = p("fixture.rs:242:8 flow_first_bound_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:245:35 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:249:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:255:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:265:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:271:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:276:12 fl_both");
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
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjSE;

impl CtxObjSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:299:8 CtxObjSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:303:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:309:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:319:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:325:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:330:12 fl_both");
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

pub fn flow_first_bound_string_any_method() {
    let _a = p("fixture.rs:345:8 flow_first_bound_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:356:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:359:35 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:363:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:369:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:379:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:385:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:390:12 fl_both");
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
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

struct CtxObjSC;

impl CtxObjSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:413:8 CtxObjSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:417:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:423:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        
        trait FlN<T> { fn fl_n(&self) -> T; }
        trait FlLoud<T> { fn fl_l(&self) -> T; }
        struct FlDog<T> { v: T, w: T }
        impl<T: Clone> FlN<T> for FlDog<T> {
            fn fl_n(&self) -> T {
                let _a = p("fixture.rs:433:16 FlDog::fl_n");
                self.v.clone()
            }
        }
        impl<T: Clone> FlLoud<T> for FlDog<T> {
            fn fl_l(&self) -> T {
                let _a = p("fixture.rs:439:16 FlDog::fl_l");
                self.w.clone()
            }
        }
        fn fl_both<T: FlMix, X: FlN<T> + FlLoud<T>>(x: &X) -> T {
            let _a = p("fixture.rs:444:12 fl_both");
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

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:459:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
