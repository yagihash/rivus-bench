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
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = 30;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    m
}

pub fn flow_elem_first_call() {
    let _a = p("fixture.rs:33:8 flow_elem_first_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_elem_first_generic() {
    let _a = p("fixture.rs:40:8 flow_elem_first_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:47:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:53:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = 30;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    m
}

pub fn flow_elem_first_closure() {
    let _a = p("fixture.rs:69:8 flow_elem_first_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:72:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:77:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let u: i64 = 30;
        let s: &[i64] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        m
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
        let _a = p("fixture.rs:103:8 CtxImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:108:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let u: i64 = 30;
        let s: &[i64] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        m
    }
}

pub fn flow_elem_first_iface() {
    let _a = p("fixture.rs:125:8 flow_elem_first_iface");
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
        let _a = p("fixture.rs:138:8 CtxBoxE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:143:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let u: i64 = 30;
        let s: &[i64] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        self.f = m;
    }
}

pub fn flow_elem_first_field() {
    let _a = p("fixture.rs:160:8 flow_elem_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:169:8 ctx_elem_e");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:174:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = 30;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    [m]
}

pub fn flow_elem_first_elem() {
    let _a = p("fixture.rs:190:8 flow_elem_first_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:198:8 ctx_out_e");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:203:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = 30;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    *ctx_o = m;
}

pub fn flow_elem_first_ref() {
    let _a = p("fixture.rs:219:8 flow_elem_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:228:8 ctx_call_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:233:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = ctx_src;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    m
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:249:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:256:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:263:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:269:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = ctx_src;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    m
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:285:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:288:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:293:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let u: i64 = ctx_src;
        let s: &[i64] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        m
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
        let _a = p("fixture.rs:319:8 CtxImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:324:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let u: i64 = ctx_src;
        let s: &[i64] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        m
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:341:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:354:8 CtxBoxC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:359:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: i64 = 10;
        let b: i64 = 20;
        let arr: [i64; 2] = [a, b];
        let u: i64 = ctx_src;
        let s: &[i64] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        self.f = m;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:376:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:385:8 ctx_elem_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:390:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = ctx_src;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    [m]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:406:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:414:8 ctx_out_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:419:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: i64 = 10;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = ctx_src;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    *ctx_o = m;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:435:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
