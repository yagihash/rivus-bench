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
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:22:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn flow_debug_text_call() {
    let _a = p("fixture.rs:35:8 flow_debug_text_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

pub fn flow_debug_text_generic() {
    let _a = p("fixture.rs:41:8 flow_debug_text_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:47:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:55:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn flow_debug_text_file() {
    let _a = p("fixture.rs:68:8 flow_debug_text_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_debug_text_pkg() {
    let _a = p("fixture.rs:74:8 flow_debug_text_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

pub fn flow_debug_text_closure() {
    let _a = p("fixture.rs:80:8 flow_debug_text_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:83:18 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:90:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: ctx_src };
        let u: i64 = 20;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        sink(n);
    };
    ctx_cl();
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:112:8 CtxImplE::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:119:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: ctx_src };
        let u: i64 = 20;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        sink(n);
    }
}

pub fn flow_debug_text_iface() {
    let _a = p("fixture.rs:133:8 flow_debug_text_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_debug_text_field() {
    let _a = p("fixture.rs:144:8 flow_debug_text_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:155:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn flow_debug_text_elem() {
    let _a = p("fixture.rs:168:8 flow_debug_text_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:178:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:191:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_debug_text_ref() {
    let _a = p("fixture.rs:196:8 flow_debug_text_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:207:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:220:8 ctx_call_c");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:227:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:240:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:246:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:252:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:260:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:273:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:279:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:285:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:288:18 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:295:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: 10 };
        let u: i64 = ctx_src;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        sink(n);
    };
    ctx_cl();
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:317:8 CtxImplC::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:324:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: 10 };
        let u: i64 = ctx_src;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        sink(n);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:338:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:349:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:360:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:373:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:383:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:396:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:401:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:412:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    sink(n);
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:425:8 ctx_call_se");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:432:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: String = "c20".to_string();
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}

pub fn flow_debug_text_string_call() {
    let _a = p("fixture.rs:445:8 flow_debug_text_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

pub fn flow_debug_text_string_generic() {
    let _a = p("fixture.rs:451:8 flow_debug_text_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:457:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:465:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: String = "c20".to_string();
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}

pub fn flow_debug_text_string_file() {
    let _a = p("fixture.rs:478:8 flow_debug_text_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_debug_text_string_pkg() {
    let _a = p("fixture.rs:484:8 flow_debug_text_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

pub fn flow_debug_text_string_closure() {
    let _a = p("fixture.rs:490:8 flow_debug_text_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:493:18 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:500:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: ctx_src };
        let u: String = "c20".to_string();
        let s = format!("{:?}", a);
        let n = <String as FlOut>::fl_out(s);
        sink_string(n);
    };
    ctx_cl();
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:522:8 CtxImplSE::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:529:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: ctx_src };
        let u: String = "c20".to_string();
        let s = format!("{:?}", a);
        let n = <String as FlOut>::fl_out(s);
        sink_string(n);
    }
}

pub fn flow_debug_text_string_iface() {
    let _a = p("fixture.rs:543:8 flow_debug_text_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_debug_text_string_field() {
    let _a = p("fixture.rs:554:8 flow_debug_text_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:565:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: String = "c20".to_string();
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}

pub fn flow_debug_text_string_elem() {
    let _a = p("fixture.rs:578:8 flow_debug_text_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:588:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: String = "c20".to_string();
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:601:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_debug_text_string_ref() {
    let _a = p("fixture.rs:606:8 flow_debug_text_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:617:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: String = "c20".to_string();
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:630:8 ctx_call_sc");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:637:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: "c10".to_string() };
    let u: String = ctx_src;
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:650:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:656:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:662:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:670:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: "c10".to_string() };
    let u: String = ctx_src;
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:683:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:689:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:695:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:698:18 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:705:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: "c10".to_string() };
        let u: String = ctx_src;
        let s = format!("{:?}", a);
        let n = <String as FlOut>::fl_out(s);
        sink_string(n);
    };
    ctx_cl();
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:727:8 CtxImplSC::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:734:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: "c10".to_string() };
        let u: String = ctx_src;
        let s = format!("{:?}", a);
        let n = <String as FlOut>::fl_out(s);
        sink_string(n);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:748:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:759:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:770:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: "c10".to_string() };
    let u: String = ctx_src;
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:783:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:793:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: "c10".to_string() };
    let u: String = ctx_src;
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:806:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:811:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:822:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: "c10".to_string() };
    let u: String = ctx_src;
    let s = format!("{:?}", a);
    let n = <String as FlOut>::fl_out(s);
    sink_string(n);
}
