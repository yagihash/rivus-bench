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
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let u: i64 = 30;
    let s: &[i64] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink(m);
}

pub fn flow_elem_first_call() {
    let _a = p("fixture.rs:41:8 flow_elem_first_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_elem_first_generic() {
    let _a = p("fixture.rs:47:8 flow_elem_first_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:53:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:58:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:64:12 FlMix::fl_mix");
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
    sink(m);
}

pub fn flow_elem_first_file() {
    let _a = p("fixture.rs:80:8 flow_elem_first_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_elem_first_pkg() {
    let _a = p("fixture.rs:86:8 flow_elem_first_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_elem_first_closure() {
    let _a = p("fixture.rs:92:8 flow_elem_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:95:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:99:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:105:16 FlMix::fl_mix");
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
        sink(m);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:130:8 CtxImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:134:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:140:16 FlMix::fl_mix");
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
        sink(m);
    }
}

pub fn flow_elem_first_iface() {
    let _a = p("fixture.rs:157:8 flow_elem_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_elem_first_field() {
    let _a = p("fixture.rs:168:8 flow_elem_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:176:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:182:12 FlMix::fl_mix");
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
    sink(m);
}

pub fn flow_elem_first_elem() {
    let _a = p("fixture.rs:198:8 flow_elem_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:205:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:211:12 FlMix::fl_mix");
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
    sink(m);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:227:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_elem_first_ref() {
    let _a = p("fixture.rs:232:8 flow_elem_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:240:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:246:12 FlMix::fl_mix");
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
    sink(m);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:262:8 ctx_call_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:266:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:272:12 FlMix::fl_mix");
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
    sink(m);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:288:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:294:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:300:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:305:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:311:12 FlMix::fl_mix");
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
    sink(m);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:327:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:333:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:339:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:342:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:346:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:352:16 FlMix::fl_mix");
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
        sink(m);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:377:8 CtxImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:381:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:387:16 FlMix::fl_mix");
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
        sink(m);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:404:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:415:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:423:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:429:12 FlMix::fl_mix");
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
    sink(m);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:445:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:452:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:458:12 FlMix::fl_mix");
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
    sink(m);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:474:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:479:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:487:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:493:12 FlMix::fl_mix");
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
    sink(m);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:509:8 ctx_call_se");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:513:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:519:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = "c30".to_string();
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

pub fn flow_elem_first_string_call() {
    let _a = p("fixture.rs:535:8 flow_elem_first_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_elem_first_string_generic() {
    let _a = p("fixture.rs:541:8 flow_elem_first_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:547:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:552:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:558:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = "c30".to_string();
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

pub fn flow_elem_first_string_file() {
    let _a = p("fixture.rs:574:8 flow_elem_first_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_elem_first_string_pkg() {
    let _a = p("fixture.rs:580:8 flow_elem_first_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_elem_first_string_closure() {
    let _a = p("fixture.rs:586:8 flow_elem_first_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:589:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:593:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:599:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = "c30".to_string();
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:624:8 CtxImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:628:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:634:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = "c30".to_string();
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    }
}

pub fn flow_elem_first_string_iface() {
    let _a = p("fixture.rs:651:8 flow_elem_first_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_elem_first_string_field() {
    let _a = p("fixture.rs:662:8 flow_elem_first_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:670:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:676:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = "c30".to_string();
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

pub fn flow_elem_first_string_elem() {
    let _a = p("fixture.rs:692:8 flow_elem_first_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:699:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:705:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = "c30".to_string();
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:721:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_elem_first_string_ref() {
    let _a = p("fixture.rs:726:8 flow_elem_first_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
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
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = "c30".to_string();
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:756:8 ctx_call_sc");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:760:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:766:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = ctx_src;
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:782:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:788:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:794:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:799:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:805:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = ctx_src;
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:821:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:827:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:833:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:836:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:840:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:846:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = ctx_src;
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:871:8 CtxImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:875:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:881:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = ctx_src;
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:898:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:909:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:917:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:923:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = ctx_src;
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:939:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:946:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:952:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = ctx_src;
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:968:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:973:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 {
        fn fl_mix(self, o: i64) -> i64 {
            let _a = p("fixture.rs:981:12 FlMix::fl_mix");
            self - o
        }
    }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:987:12 FlMix::fl_mix");
            format!("{}{}", self, o)
        }
    }
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let u: String = ctx_src;
    let s: &[String] = &arr;
    let x = s[0].clone();
    let y = s[1].clone();
    let m = x.fl_mix(y);
    sink_string(m);
}

pub fn flow_elem_first_bound() {
    let _a = p("fixture.rs:1003:8 flow_elem_first_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1009:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1021:8 CtxBoundImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1025:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1031:16 FlMix::fl_mix");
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
        sink(m);
    }
}

pub fn flow_elem_first_impl_arg() {
    let _a = p("fixture.rs:1048:8 flow_elem_first_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1054:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1066:8 CtxImplArgImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1070:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1076:16 FlMix::fl_mix");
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
        sink(m);
    }
}

pub fn flow_elem_first_impl_ret() {
    let _a = p("fixture.rs:1093:8 flow_elem_first_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1100:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1112:8 CtxMakeImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1116:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1122:16 FlMix::fl_mix");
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
        sink(m);
    }
}

pub fn flow_elem_first_bound_dyn() {
    let _a = p("fixture.rs:1139:8 flow_elem_first_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1145:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1157:8 CtxDynImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1161:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1167:16 FlMix::fl_mix");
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
        sink(m);
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1184:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1190:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1202:8 CtxBoundImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1206:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1212:16 FlMix::fl_mix");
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
        sink(m);
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1229:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1235:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1247:8 CtxImplArgImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1251:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1257:16 FlMix::fl_mix");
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
        sink(m);
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1274:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1281:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1293:8 CtxMakeImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1297:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1303:16 FlMix::fl_mix");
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
        sink(m);
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1320:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1326:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1338:8 CtxDynImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1342:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1348:16 FlMix::fl_mix");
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
        sink(m);
    }
}

pub fn flow_elem_first_string_bound() {
    let _a = p("fixture.rs:1365:8 flow_elem_first_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1371:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1383:8 CtxBoundImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1387:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1393:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = "c30".to_string();
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    }
}

pub fn flow_elem_first_string_impl_arg() {
    let _a = p("fixture.rs:1410:8 flow_elem_first_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1416:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1428:8 CtxImplArgImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1432:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1438:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = "c30".to_string();
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    }
}

pub fn flow_elem_first_string_impl_ret() {
    let _a = p("fixture.rs:1455:8 flow_elem_first_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1462:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1474:8 CtxMakeImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1478:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1484:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = "c30".to_string();
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    }
}

pub fn flow_elem_first_string_bound_dyn() {
    let _a = p("fixture.rs:1501:8 flow_elem_first_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1507:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1519:8 CtxDynImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1523:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1529:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = "c30".to_string();
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    }
}

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1546:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1552:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1564:8 CtxBoundImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1568:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1574:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = ctx_src;
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    }
}

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1591:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1597:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1609:8 CtxImplArgImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1613:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1619:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = ctx_src;
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    }
}

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1636:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1643:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1655:8 CtxMakeImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1659:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1665:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = ctx_src;
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    }
}

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1682:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1688:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1700:8 CtxDynImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 {
            fn fl_mix(self, o: i64) -> i64 {
                let _a = p("fixture.rs:1704:16 FlMix::fl_mix");
                self - o
            }
        }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:1710:16 FlMix::fl_mix");
                format!("{}{}", self, o)
            }
        }
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let arr: [String; 2] = [a, b];
        let u: String = ctx_src;
        let s: &[String] = &arr;
        let x = s[0].clone();
        let y = s[1].clone();
        let m = x.fl_mix(y);
        sink_string(m);
    }
}
