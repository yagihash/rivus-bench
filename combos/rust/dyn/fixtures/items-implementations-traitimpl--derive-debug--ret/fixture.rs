use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_debug_text_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_debug_text_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:24:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: ctx_src };
        let u: i64 = 20;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        n
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:46:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:49:34 closure");
        #[derive(Debug)]
        struct FlP<T> { v: T }
        
        trait FlOut { fn fl_out(s: String) -> Self; }
        impl FlOut for i64 {
            fn fl_out(s: String) -> i64 {
                let _a = p("fixture.rs:56:16 FlOut::fl_out");
                s.len() as i64
            }
        }
        impl FlOut for String { fn fl_out(s: String) -> String { s } }
        let a = FlP { v: 10 };
        let u: i64 = ctx_src;
        let s = format!("{:?}", a);
        let n = <i64 as FlOut>::fl_out(s);
        n
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
