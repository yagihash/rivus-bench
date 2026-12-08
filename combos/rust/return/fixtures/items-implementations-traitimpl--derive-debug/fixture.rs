use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:12:8 ctx_call_e");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:19:12 FlOut::fl_out");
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
    let _a = p("fixture.rs:32:8 flow_debug_text_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_debug_text_generic() {
    let _a = p("fixture.rs:39:8 flow_debug_text_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:46:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:54:12 FlOut::fl_out");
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

pub fn flow_debug_text_closure() {
    let _a = p("fixture.rs:67:8 flow_debug_text_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:70:18 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:77:16 FlOut::fl_out");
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
        let _a = p("fixture.rs:100:8 CtxImplE::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:107:16 FlOut::fl_out");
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
    let _a = p("fixture.rs:121:8 flow_debug_text_iface");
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
        let _a = p("fixture.rs:134:8 CtxBoxE::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:141:16 FlOut::fl_out");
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
    let _a = p("fixture.rs:155:8 flow_debug_text_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:164:8 ctx_elem_e");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:171:12 FlOut::fl_out");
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
    let _a = p("fixture.rs:184:8 flow_debug_text_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:192:8 ctx_out_e");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:199:12 FlOut::fl_out");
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
    let _a = p("fixture.rs:212:8 flow_debug_text_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:221:8 ctx_call_c");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:228:12 FlOut::fl_out");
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
    let _a = p("fixture.rs:241:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:248:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:255:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:263:12 FlOut::fl_out");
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

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:276:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:279:18 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:286:16 FlOut::fl_out");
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
        let _a = p("fixture.rs:309:8 CtxImplC::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:316:16 FlOut::fl_out");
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
    let _a = p("fixture.rs:330:8 ctrl_1_iface");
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
        let _a = p("fixture.rs:343:8 CtxBoxC::run");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:350:16 FlOut::fl_out");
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
    let _a = p("fixture.rs:364:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:373:8 ctx_elem_c");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:380:12 FlOut::fl_out");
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
    let _a = p("fixture.rs:393:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:401:8 ctx_out_c");
    #[derive(Debug)]
    struct FlP<T> { v: T }
    
    trait FlOut { fn fl_out(s: String) -> Self; }
    impl FlOut for i64 {
        fn fl_out(s: String) -> i64 {
            let _a = p("fixture.rs:408:12 FlOut::fl_out");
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
    let _a = p("fixture.rs:421:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
