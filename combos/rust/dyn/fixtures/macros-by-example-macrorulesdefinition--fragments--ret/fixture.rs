use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

type CtxFne = Box<dyn Fn(i64) -> i64>;

pub fn flow_block_fragment_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_block_fragment_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:17:34 closure");
        macro_rules! blk {
            ($b:block) => { $b };
        }
        macro_rules! arm {
            ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
        }
        let x: i64 = ctx_src;
        let y: i64 = 20;
        let u: i64 = 30;
        let other = blk!({ u });
        let r = blk!({ x });
        let zero = 0;
        let mark = -5;
        let m = arm!(y & 1 => 1, zero, mark);
        r + &m
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

type CtxFni = Box<dyn Fn(i64) -> i64>;

pub fn flow_pat_fragment_any_downcast() {
    let _a = p("fixture.rs:45:8 flow_pat_fragment_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:48:34 closure");
        macro_rules! blk {
            ($b:block) => { $b };
        }
        macro_rules! arm {
            ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
        }
        let x: i64 = 10;
        let y: i64 = ctx_src;
        let u: i64 = 30;
        let other = blk!({ u });
        let r = blk!({ x });
        let zero = 0;
        let mark = -5;
        let m = arm!(y & 1 => 1, zero, mark);
        r + &m
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}

type CtxFnc = Box<dyn Fn(i64) -> i64>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:76:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| -> i64 {
        let _a = p("fixture.rs:79:34 closure");
        macro_rules! blk {
            ($b:block) => { $b };
        }
        macro_rules! arm {
            ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
        }
        let x: i64 = 10;
        let y: i64 = 20;
        let u: i64 = ctx_src;
        let other = blk!({ u });
        let r = blk!({ x });
        let zero = 0;
        let mark = -5;
        let m = arm!(y & 1 => 1, zero, mark);
        r + &m
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64) -> i64> =
        ctx_d.unwrap();
    let ctx_r = ctx_f(ctx_s);
    sink(ctx_r);
}
