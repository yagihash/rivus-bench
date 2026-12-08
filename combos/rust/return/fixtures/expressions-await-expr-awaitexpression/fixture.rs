use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

async fn flow_await_output_call_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:12:10 flow_await_output_call_leaf");
    n
}

// Pending once (flow_await_output_call_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_call_held(n: i64) -> i64 {
    let _a = p("fixture.rs:18:10 flow_await_output_call_held");
    let _y = flow_await_output_call_Yield { ready: false }.await;
    n
}

fn flow_await_output_call_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:24:4 flow_await_output_call_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_call_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_call_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:42:8 flow_await_output_call_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:52:8 ctx_call_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let unused = flow_await_output_call_leaf(u);
    let fut = async move {
        let one = flow_await_output_call_leaf(a).await;
        let two = flow_await_output_call_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_call_block_on(fut);
    r
}

pub fn flow_await_output_call() {
    let _a = p("fixture.rs:67:8 flow_await_output_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

async fn flow_await_output_generic_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:74:10 flow_await_output_generic_leaf");
    n
}

// Pending once (flow_await_output_generic_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_generic_held(n: i64) -> i64 {
    let _a = p("fixture.rs:80:10 flow_await_output_generic_held");
    let _y = flow_await_output_generic_Yield { ready: false }.await;
    n
}

fn flow_await_output_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:86:4 flow_await_output_generic_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_generic_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_generic_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:104:8 flow_await_output_generic_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_generic() {
    let _a = p("fixture.rs:114:8 flow_await_output_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:121:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let unused = flow_await_output_generic_leaf(u);
    let fut = async move {
        let one = flow_await_output_generic_leaf(a).await;
        let two = flow_await_output_generic_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_generic_block_on(fut);
    r
}

async fn flow_await_output_closure_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:137:10 flow_await_output_closure_leaf");
    n
}

// Pending once (flow_await_output_closure_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_closure_held(n: i64) -> i64 {
    let _a = p("fixture.rs:143:10 flow_await_output_closure_held");
    let _y = flow_await_output_closure_Yield { ready: false }.await;
    n
}

fn flow_await_output_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:149:4 flow_await_output_closure_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_closure_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_closure_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:167:8 flow_await_output_closure_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_closure() {
    let _a = p("fixture.rs:177:8 flow_await_output_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:180:18 closure");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let unused = flow_await_output_closure_leaf(u);
        let fut = async move {
            let one = flow_await_output_closure_leaf(a).await;
            let two = flow_await_output_closure_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_closure_block_on(fut);
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

async fn flow_await_output_iface_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:198:10 flow_await_output_iface_leaf");
    n
}

// Pending once (flow_await_output_iface_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_iface_held(n: i64) -> i64 {
    let _a = p("fixture.rs:204:10 flow_await_output_iface_held");
    let _y = flow_await_output_iface_Yield { ready: false }.await;
    n
}

fn flow_await_output_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:210:4 flow_await_output_iface_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_iface_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_iface_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:228:8 flow_await_output_iface_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:245:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let unused = flow_await_output_iface_leaf(u);
        let fut = async move {
            let one = flow_await_output_iface_leaf(a).await;
            let two = flow_await_output_iface_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_iface_block_on(fut);
        r
    }
}

pub fn flow_await_output_iface() {
    let _a = p("fixture.rs:261:8 flow_await_output_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

async fn flow_await_output_field_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:269:10 flow_await_output_field_leaf");
    n
}

// Pending once (flow_await_output_field_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_field_held(n: i64) -> i64 {
    let _a = p("fixture.rs:275:10 flow_await_output_field_held");
    let _y = flow_await_output_field_Yield { ready: false }.await;
    n
}

fn flow_await_output_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:281:4 flow_await_output_field_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_field_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_field_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:299:8 flow_await_output_field_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:314:8 CtxBoxE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let unused = flow_await_output_field_leaf(u);
        let fut = async move {
            let one = flow_await_output_field_leaf(a).await;
            let two = flow_await_output_field_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_field_block_on(fut);
        self.f = r;
    }
}

pub fn flow_await_output_field() {
    let _a = p("fixture.rs:330:8 flow_await_output_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

async fn flow_await_output_elem_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:339:10 flow_await_output_elem_leaf");
    n
}

// Pending once (flow_await_output_elem_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_elem_held(n: i64) -> i64 {
    let _a = p("fixture.rs:345:10 flow_await_output_elem_held");
    let _y = flow_await_output_elem_Yield { ready: false }.await;
    n
}

fn flow_await_output_elem_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:351:4 flow_await_output_elem_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_elem_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_elem_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:369:8 flow_await_output_elem_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:379:8 ctx_elem_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let unused = flow_await_output_elem_leaf(u);
    let fut = async move {
        let one = flow_await_output_elem_leaf(a).await;
        let two = flow_await_output_elem_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_elem_block_on(fut);
    [r]
}

pub fn flow_await_output_elem() {
    let _a = p("fixture.rs:394:8 flow_await_output_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

async fn flow_await_output_ref_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:402:10 flow_await_output_ref_leaf");
    n
}

// Pending once (flow_await_output_ref_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_ref_held(n: i64) -> i64 {
    let _a = p("fixture.rs:408:10 flow_await_output_ref_held");
    let _y = flow_await_output_ref_Yield { ready: false }.await;
    n
}

fn flow_await_output_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:414:4 flow_await_output_ref_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_ref_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_ref_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:432:8 flow_await_output_ref_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:442:8 ctx_out_e");
    let a: i64 = ctx_src;
    let b: i64 = 20;
    let u: i64 = 30;
    let unused = flow_await_output_ref_leaf(u);
    let fut = async move {
        let one = flow_await_output_ref_leaf(a).await;
        let two = flow_await_output_ref_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_ref_block_on(fut);
    *ctx_o = r;
}

pub fn flow_await_output_ref() {
    let _a = p("fixture.rs:457:8 flow_await_output_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

async fn ctrl_1_call_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:466:10 ctrl_1_call_leaf");
    n
}

// Pending once (ctrl_1_call_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_call_held(n: i64) -> i64 {
    let _a = p("fixture.rs:472:10 ctrl_1_call_held");
    let _y = ctrl_1_call_Yield { ready: false }.await;
    n
}

fn ctrl_1_call_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:478:4 ctrl_1_call_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_call_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_call_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:496:8 ctrl_1_call_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:506:8 ctx_call_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let unused = ctrl_1_call_leaf(u);
    let fut = async move {
        let one = ctrl_1_call_leaf(a).await;
        let two = ctrl_1_call_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_1_call_block_on(fut);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:521:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

async fn ctrl_1_generic_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:528:10 ctrl_1_generic_leaf");
    n
}

// Pending once (ctrl_1_generic_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_generic_held(n: i64) -> i64 {
    let _a = p("fixture.rs:534:10 ctrl_1_generic_held");
    let _y = ctrl_1_generic_Yield { ready: false }.await;
    n
}

fn ctrl_1_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:540:4 ctrl_1_generic_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_generic_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_generic_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:558:8 ctrl_1_generic_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:568:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:575:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let unused = ctrl_1_generic_leaf(u);
    let fut = async move {
        let one = ctrl_1_generic_leaf(a).await;
        let two = ctrl_1_generic_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_1_generic_block_on(fut);
    r
}

async fn ctrl_1_closure_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:591:10 ctrl_1_closure_leaf");
    n
}

// Pending once (ctrl_1_closure_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_closure_held(n: i64) -> i64 {
    let _a = p("fixture.rs:597:10 ctrl_1_closure_held");
    let _y = ctrl_1_closure_Yield { ready: false }.await;
    n
}

fn ctrl_1_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:603:4 ctrl_1_closure_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_closure_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_closure_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:621:8 ctrl_1_closure_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:631:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:634:18 closure");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let unused = ctrl_1_closure_leaf(u);
        let fut = async move {
            let one = ctrl_1_closure_leaf(a).await;
            let two = ctrl_1_closure_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_1_closure_block_on(fut);
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

async fn ctrl_1_iface_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:652:10 ctrl_1_iface_leaf");
    n
}

// Pending once (ctrl_1_iface_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_iface_held(n: i64) -> i64 {
    let _a = p("fixture.rs:658:10 ctrl_1_iface_held");
    let _y = ctrl_1_iface_Yield { ready: false }.await;
    n
}

fn ctrl_1_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:664:4 ctrl_1_iface_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_iface_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_iface_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:682:8 ctrl_1_iface_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:699:8 CtxImplC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let unused = ctrl_1_iface_leaf(u);
        let fut = async move {
            let one = ctrl_1_iface_leaf(a).await;
            let two = ctrl_1_iface_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_1_iface_block_on(fut);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:715:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

async fn ctrl_1_field_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:723:10 ctrl_1_field_leaf");
    n
}

// Pending once (ctrl_1_field_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_field_held(n: i64) -> i64 {
    let _a = p("fixture.rs:729:10 ctrl_1_field_held");
    let _y = ctrl_1_field_Yield { ready: false }.await;
    n
}

fn ctrl_1_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:735:4 ctrl_1_field_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_field_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_field_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:753:8 ctrl_1_field_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:768:8 CtxBoxC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let unused = ctrl_1_field_leaf(u);
        let fut = async move {
            let one = ctrl_1_field_leaf(a).await;
            let two = ctrl_1_field_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_1_field_block_on(fut);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:784:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

async fn ctrl_1_elem_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:793:10 ctrl_1_elem_leaf");
    n
}

// Pending once (ctrl_1_elem_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_elem_held(n: i64) -> i64 {
    let _a = p("fixture.rs:799:10 ctrl_1_elem_held");
    let _y = ctrl_1_elem_Yield { ready: false }.await;
    n
}

fn ctrl_1_elem_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:805:4 ctrl_1_elem_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_elem_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_elem_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:823:8 ctrl_1_elem_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:833:8 ctx_elem_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let unused = ctrl_1_elem_leaf(u);
    let fut = async move {
        let one = ctrl_1_elem_leaf(a).await;
        let two = ctrl_1_elem_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_1_elem_block_on(fut);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:848:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

async fn ctrl_1_ref_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:856:10 ctrl_1_ref_leaf");
    n
}

// Pending once (ctrl_1_ref_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_ref_held(n: i64) -> i64 {
    let _a = p("fixture.rs:862:10 ctrl_1_ref_held");
    let _y = ctrl_1_ref_Yield { ready: false }.await;
    n
}

fn ctrl_1_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:868:4 ctrl_1_ref_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_ref_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_ref_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:886:8 ctrl_1_ref_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:896:8 ctx_out_c");
    let a: i64 = 10;
    let b: i64 = 20;
    let u: i64 = ctx_src;
    let unused = ctrl_1_ref_leaf(u);
    let fut = async move {
        let one = ctrl_1_ref_leaf(a).await;
        let two = ctrl_1_ref_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_1_ref_block_on(fut);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:911:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
