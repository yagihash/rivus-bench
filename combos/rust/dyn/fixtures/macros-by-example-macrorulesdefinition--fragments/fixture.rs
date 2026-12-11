use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_block_fragment_any_downcast() {
    let _a = p("fixture.rs:14:8 flow_block_fragment_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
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
        sink(r + &m);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFni = Box<dyn Fn(i64)>;

pub fn flow_pat_fragment_any_downcast() {
    let _a = p("fixture.rs:44:8 flow_pat_fragment_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFni = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:47:34 closure");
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
        sink(r + &m);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFni>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:74:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:77:34 closure");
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
        sink(r + &m);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_block_fragment_string_any_downcast() {
    let _a = p("fixture.rs:104:8 flow_block_fragment_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:107:35 closure");
        macro_rules! blk {
            ($b:block) => { $b };
        }
        macro_rules! arm {
            ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
        }
        let x: String = ctx_src;
        let y: i64 = 20;
        let u: String = "c30".to_string();
        let other = blk!({ u });
        let r = blk!({ x });
        let zero = String::new();
        let mark = "mark".to_string();
        let m = arm!(y & 1 => 1, zero, mark);
        sink_string(r + &m);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:134:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:137:35 closure");
        macro_rules! blk {
            ($b:block) => { $b };
        }
        macro_rules! arm {
            ($e:expr => $p:pat, $t:expr, $f:expr) => { match $e { $p => $t, _ => $f } };
        }
        let x: String = "c10".to_string();
        let y: i64 = 20;
        let u: String = ctx_src;
        let other = blk!({ u });
        let r = blk!({ x });
        let zero = String::new();
        let mark = "mark".to_string();
        let m = arm!(y & 1 => 1, zero, mark);
        sink_string(r + &m);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}
