use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

fn flow_move_capture_call_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:15:4 flow_move_capture_call_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:26:8 ctx_call_e");
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_call_block_on(fut);
    sink(r);
}

pub fn flow_move_capture_call() {
    let _a = p("fixture.rs:37:8 flow_move_capture_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

fn flow_move_capture_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:43:4 flow_move_capture_generic_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn flow_move_capture_generic() {
    let _a = p("fixture.rs:54:8 flow_move_capture_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:60:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_generic_block_on(fut);
    sink(r);
}

pub fn flow_move_capture_file() {
    let _a = p("fixture.rs:72:8 flow_move_capture_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_move_capture_pkg() {
    let _a = p("fixture.rs:78:8 flow_move_capture_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

fn flow_move_capture_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:84:4 flow_move_capture_closure_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn flow_move_capture_closure() {
    let _a = p("fixture.rs:95:8 flow_move_capture_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:98:18 closure");
        let mut x: i64 = ctx_src;
        let w: i64 = 20;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = flow_move_capture_closure_block_on(fut);
        sink(r);
    };
    ctx_cl();
}

fn flow_move_capture_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:111:4 flow_move_capture_iface_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:129:8 CtxImplE::run");
        let mut x: i64 = ctx_src;
        let w: i64 = 20;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = flow_move_capture_iface_block_on(fut);
        sink(r);
    }
}

pub fn flow_move_capture_iface() {
    let _a = p("fixture.rs:141:8 flow_move_capture_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

fn flow_move_capture_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:148:4 flow_move_capture_field_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

struct CtxBoxE {
    f: i64,
}

pub fn flow_move_capture_field() {
    let _a = p("fixture.rs:163:8 flow_move_capture_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_field_block_on(fut);
    sink(r);
}

fn flow_move_capture_elem_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:178:4 flow_move_capture_elem_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn flow_move_capture_elem() {
    let _a = p("fixture.rs:189:8 flow_move_capture_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_elem_block_on(fut);
    sink(r);
}

fn flow_move_capture_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:203:4 flow_move_capture_ref_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:214:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_move_capture_ref() {
    let _a = p("fixture.rs:219:8 flow_move_capture_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_ref_block_on(fut);
    sink(r);
}

fn ctrl_1_call_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:234:4 ctrl_1_call_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:245:8 ctx_call_c");
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_call_block_on(fut);
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:256:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

fn ctrl_1_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:262:4 ctrl_1_generic_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:273:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:279:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_generic_block_on(fut);
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:291:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:297:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

fn ctrl_1_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:303:4 ctrl_1_closure_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:314:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:317:18 closure");
        let mut x: i64 = 10;
        let w: i64 = ctx_src;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = ctrl_1_closure_block_on(fut);
        sink(r);
    };
    ctx_cl();
}

fn ctrl_1_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:330:4 ctrl_1_iface_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:348:8 CtxImplC::run");
        let mut x: i64 = 10;
        let w: i64 = ctx_src;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = ctrl_1_iface_block_on(fut);
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:360:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

fn ctrl_1_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:367:4 ctrl_1_field_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

struct CtxBoxC {
    f: i64,
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:382:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_field_block_on(fut);
    sink(r);
}

fn ctrl_1_elem_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:397:4 ctrl_1_elem_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:408:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_elem_block_on(fut);
    sink(r);
}

fn ctrl_1_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:422:4 ctrl_1_ref_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:433:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:438:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_ref_block_on(fut);
    sink(r);
}

fn flow_move_capture_string_call_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:453:4 flow_move_capture_string_call_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:464:8 ctx_call_se");
    let mut x: String = ctx_src;
    let w: String = "c20".to_string();
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_string_call_block_on(fut);
    sink_string(r);
}

pub fn flow_move_capture_string_call() {
    let _a = p("fixture.rs:475:8 flow_move_capture_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

fn flow_move_capture_string_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:481:4 flow_move_capture_string_generic_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn flow_move_capture_string_generic() {
    let _a = p("fixture.rs:492:8 flow_move_capture_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:498:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let mut x: String = ctx_src;
    let w: String = "c20".to_string();
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_string_generic_block_on(fut);
    sink_string(r);
}

pub fn flow_move_capture_string_file() {
    let _a = p("fixture.rs:510:8 flow_move_capture_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_move_capture_string_pkg() {
    let _a = p("fixture.rs:516:8 flow_move_capture_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

fn flow_move_capture_string_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:522:4 flow_move_capture_string_closure_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn flow_move_capture_string_closure() {
    let _a = p("fixture.rs:533:8 flow_move_capture_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:536:18 closure");
        let mut x: String = ctx_src;
        let w: String = "c20".to_string();
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = flow_move_capture_string_closure_block_on(fut);
        sink_string(r);
    };
    ctx_cl();
}

fn flow_move_capture_string_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:549:4 flow_move_capture_string_iface_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:567:8 CtxImplSE::run");
        let mut x: String = ctx_src;
        let w: String = "c20".to_string();
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = flow_move_capture_string_iface_block_on(fut);
        sink_string(r);
    }
}

pub fn flow_move_capture_string_iface() {
    let _a = p("fixture.rs:579:8 flow_move_capture_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

fn flow_move_capture_string_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:586:4 flow_move_capture_string_field_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_move_capture_string_field() {
    let _a = p("fixture.rs:601:8 flow_move_capture_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut x: String = ctx_src;
    let w: String = "c20".to_string();
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_string_field_block_on(fut);
    sink_string(r);
}

fn flow_move_capture_string_elem_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:616:4 flow_move_capture_string_elem_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn flow_move_capture_string_elem() {
    let _a = p("fixture.rs:627:8 flow_move_capture_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let mut x: String = ctx_src;
    let w: String = "c20".to_string();
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_string_elem_block_on(fut);
    sink_string(r);
}

fn flow_move_capture_string_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:641:4 flow_move_capture_string_ref_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:652:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_move_capture_string_ref() {
    let _a = p("fixture.rs:657:8 flow_move_capture_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut x: String = ctx_src;
    let w: String = "c20".to_string();
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_string_ref_block_on(fut);
    sink_string(r);
}

fn ctrl_2_call_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:672:4 ctrl_2_call_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:683:8 ctx_call_sc");
    let mut x: String = "c10".to_string();
    let w: String = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_2_call_block_on(fut);
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:694:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

fn ctrl_2_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:700:4 ctrl_2_generic_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:711:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:717:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let mut x: String = "c10".to_string();
    let w: String = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_2_generic_block_on(fut);
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:729:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:735:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

fn ctrl_2_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:741:4 ctrl_2_closure_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:752:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:755:18 closure");
        let mut x: String = "c10".to_string();
        let w: String = ctx_src;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = ctrl_2_closure_block_on(fut);
        sink_string(r);
    };
    ctx_cl();
}

fn ctrl_2_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:768:4 ctrl_2_iface_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:786:8 CtxImplSC::run");
        let mut x: String = "c10".to_string();
        let w: String = ctx_src;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = ctrl_2_iface_block_on(fut);
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:798:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

fn ctrl_2_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:805:4 ctrl_2_field_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:820:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let mut x: String = "c10".to_string();
    let w: String = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_2_field_block_on(fut);
    sink_string(r);
}

fn ctrl_2_elem_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:835:4 ctrl_2_elem_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:846:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let mut x: String = "c10".to_string();
    let w: String = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_2_elem_block_on(fut);
    sink_string(r);
}

fn ctrl_2_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:860:4 ctrl_2_ref_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:871:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:876:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let mut x: String = "c10".to_string();
    let w: String = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_2_ref_block_on(fut);
    sink_string(r);
}
