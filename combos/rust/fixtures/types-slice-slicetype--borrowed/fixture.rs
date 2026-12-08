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
    let _a = p("fixture.rs:36:8 flow_elem_first_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_elem_first_generic() {
    let _a = p("fixture.rs:42:8 flow_elem_first_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:48:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:54:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:70:8 flow_elem_first_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_elem_first_pkg() {
    let _a = p("fixture.rs:76:8 flow_elem_first_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_elem_first_closure() {
    let _a = p("fixture.rs:82:8 flow_elem_first_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:85:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:90:16 FlMix::fl_mix");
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
        let _a = p("fixture.rs:115:8 CtxImplE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:120:16 FlMix::fl_mix");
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
    let _a = p("fixture.rs:137:8 flow_elem_first_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_elem_first_field() {
    let _a = p("fixture.rs:148:8 flow_elem_first_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:157:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:173:8 flow_elem_first_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:181:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:197:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_elem_first_ref() {
    let _a = p("fixture.rs:202:8 flow_elem_first_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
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

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:227:8 ctx_call_c");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:232:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:248:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:254:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:260:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:266:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:282:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:288:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:294:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:297:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:302:16 FlMix::fl_mix");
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
        let _a = p("fixture.rs:327:8 CtxImplC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:332:16 FlMix::fl_mix");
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
    let _a = p("fixture.rs:349:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:360:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:369:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:385:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:393:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:409:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:414:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:423:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:439:8 ctx_call_se");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:444:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:460:8 flow_elem_first_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_elem_first_string_generic() {
    let _a = p("fixture.rs:466:8 flow_elem_first_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:472:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:478:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:494:8 flow_elem_first_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_elem_first_string_pkg() {
    let _a = p("fixture.rs:500:8 flow_elem_first_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_elem_first_string_closure() {
    let _a = p("fixture.rs:506:8 flow_elem_first_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:509:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:514:16 FlMix::fl_mix");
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
        let _a = p("fixture.rs:539:8 CtxImplSE::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:544:16 FlMix::fl_mix");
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
    let _a = p("fixture.rs:561:8 flow_elem_first_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_elem_first_string_field() {
    let _a = p("fixture.rs:572:8 flow_elem_first_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:581:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:597:8 flow_elem_first_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:605:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:621:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_elem_first_string_ref() {
    let _a = p("fixture.rs:626:8 flow_elem_first_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:635:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:651:8 ctx_call_sc");
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:656:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:672:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:678:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:684:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:690:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:706:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:712:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:718:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:721:18 closure");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:726:16 FlMix::fl_mix");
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
        let _a = p("fixture.rs:751:8 CtxImplSC::run");
        trait FlMix { fn fl_mix(self, o: Self) -> Self; }
        impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
        impl FlMix for String {
            fn fl_mix(self, o: String) -> String {
                let _a = p("fixture.rs:756:16 FlMix::fl_mix");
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
    let _a = p("fixture.rs:773:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:784:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:793:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:809:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:817:12 FlMix::fl_mix");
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
    let _a = p("fixture.rs:833:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:838:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    trait FlMix { fn fl_mix(self, o: Self) -> Self; }
    impl FlMix for i64 { fn fl_mix(self, o: i64) -> i64 { self - o } }
    impl FlMix for String {
        fn fl_mix(self, o: String) -> String {
            let _a = p("fixture.rs:847:12 FlMix::fl_mix");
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
