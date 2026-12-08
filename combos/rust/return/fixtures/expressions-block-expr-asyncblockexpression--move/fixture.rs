use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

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

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:26:8 ctx_call_e");
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_call_block_on(fut);
    r
}

pub fn flow_move_capture_call() {
    let _a = p("fixture.rs:37:8 flow_move_capture_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

fn flow_move_capture_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:44:4 flow_move_capture_generic_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn flow_move_capture_generic() {
    let _a = p("fixture.rs:55:8 flow_move_capture_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:62:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_generic_block_on(fut);
    r
}

pub fn flow_move_capture_file() {
    let _a = p("fixture.rs:74:8 flow_move_capture_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_move_capture_pkg() {
    let _a = p("fixture.rs:81:8 flow_move_capture_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

fn flow_move_capture_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:88:4 flow_move_capture_closure_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn flow_move_capture_closure() {
    let _a = p("fixture.rs:99:8 flow_move_capture_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:102:18 closure");
        let mut x: i64 = ctx_src;
        let w: i64 = 20;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = flow_move_capture_closure_block_on(fut);
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

fn flow_move_capture_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:116:4 flow_move_capture_iface_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:134:8 CtxImplE::run");
        let mut x: i64 = ctx_src;
        let w: i64 = 20;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = flow_move_capture_iface_block_on(fut);
        r
    }
}

pub fn flow_move_capture_iface() {
    let _a = p("fixture.rs:146:8 flow_move_capture_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn flow_move_capture_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:154:4 flow_move_capture_field_block_on");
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

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:170:8 CtxBoxE::run");
        let mut x: i64 = ctx_src;
        let w: i64 = 20;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = flow_move_capture_field_block_on(fut);
        self.f = r;
    }
}

pub fn flow_move_capture_field() {
    let _a = p("fixture.rs:182:8 flow_move_capture_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

fn flow_move_capture_elem_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:191:4 flow_move_capture_elem_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:202:8 ctx_elem_e");
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_elem_block_on(fut);
    [r]
}

pub fn flow_move_capture_elem() {
    let _a = p("fixture.rs:213:8 flow_move_capture_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

fn flow_move_capture_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:221:4 flow_move_capture_ref_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:232:8 ctx_out_e");
    let mut x: i64 = ctx_src;
    let w: i64 = 20;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = flow_move_capture_ref_block_on(fut);
    *ctx_o = r;
}

pub fn flow_move_capture_ref() {
    let _a = p("fixture.rs:243:8 flow_move_capture_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

fn ctrl_1_call_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:252:4 ctrl_1_call_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:263:8 ctx_call_c");
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_call_block_on(fut);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:274:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

fn ctrl_1_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:281:4 ctrl_1_generic_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:292:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:299:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_generic_block_on(fut);
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:311:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:318:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

fn ctrl_1_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:325:4 ctrl_1_closure_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:336:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:339:18 closure");
        let mut x: i64 = 10;
        let w: i64 = ctx_src;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = ctrl_1_closure_block_on(fut);
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

fn ctrl_1_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:353:4 ctrl_1_iface_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:371:8 CtxImplC::run");
        let mut x: i64 = 10;
        let w: i64 = ctx_src;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = ctrl_1_iface_block_on(fut);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:383:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctrl_1_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:391:4 ctrl_1_field_block_on");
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

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:407:8 CtxBoxC::run");
        let mut x: i64 = 10;
        let w: i64 = ctx_src;
        let fut = async move { x.clone() };
        x = w;
        let kept = x;
        let r = ctrl_1_field_block_on(fut);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:419:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

fn ctrl_1_elem_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:428:4 ctrl_1_elem_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:439:8 ctx_elem_c");
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_elem_block_on(fut);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:450:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

fn ctrl_1_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:458:4 ctrl_1_ref_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:469:8 ctx_out_c");
    let mut x: i64 = 10;
    let w: i64 = ctx_src;
    let fut = async move { x.clone() };
    x = w;
    let kept = x;
    let r = ctrl_1_ref_block_on(fut);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:480:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
