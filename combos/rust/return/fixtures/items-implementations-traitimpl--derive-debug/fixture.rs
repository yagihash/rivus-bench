use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    n
}

pub fn flow_debug_text_call() {
    let _a = p("fixture.rs:35:8 flow_debug_text_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_debug_text_generic() {
    let _a = p("fixture.rs:42:8 flow_debug_text_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:49:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:57:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    n
}

pub fn flow_debug_text_file() {
    let _a = p("fixture.rs:70:8 flow_debug_text_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_debug_text_pkg() {
    let _a = p("fixture.rs:77:8 flow_debug_text_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_debug_text_closure() {
    let _a = p("fixture.rs:84:8 flow_debug_text_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:87:18 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:94:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: ctx_src };
        let u: i64 = 20;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        n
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
        let _a = p("fixture.rs:117:8 CtxImplE::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:124:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: ctx_src };
        let u: i64 = 20;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        n
    }
}

pub fn flow_debug_text_iface() {
    let _a = p("fixture.rs:138:8 flow_debug_text_iface");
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
        let _a = p("fixture.rs:151:8 CtxBoxE::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:158:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: ctx_src };
        let u: i64 = 20;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        self.f = n;
    }
}

pub fn flow_debug_text_field() {
    let _a = p("fixture.rs:172:8 flow_debug_text_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:181:8 ctx_elem_e");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:188:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    [n]
}

pub fn flow_debug_text_elem() {
    let _a = p("fixture.rs:201:8 flow_debug_text_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:209:8 ctx_out_e");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:216:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: ctx_src };
    let u: i64 = 20;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    *ctx_o = n;
}

pub fn flow_debug_text_ref() {
    let _a = p("fixture.rs:229:8 flow_debug_text_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:238:8 ctx_call_c");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:245:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    n
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:258:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:265:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:272:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:280:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    n
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:293:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:300:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:307:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:310:18 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:317:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: 10 };
        let u: i64 = ctx_src;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        n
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
        let _a = p("fixture.rs:340:8 CtxImplC::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:347:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: 10 };
        let u: i64 = ctx_src;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        n
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:361:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:374:8 CtxBoxC::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:381:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: 10 };
        let u: i64 = ctx_src;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        self.f = n;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:395:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:404:8 ctx_elem_c");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:411:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    [n]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:424:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:432:8 ctx_out_c");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:439:12 FlOut::fl_out");
            s.len() as i64
        }
    }
    impl FlOut for String { fn fl_out(s: String) -> String { s } }
    let a = FlP { v: 10 };
    let u: i64 = ctx_src;
    let s = format!("{:?}", a);
    let n = <i64 as FlOut>::fl_out(s);
    *ctx_o = n;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:452:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
