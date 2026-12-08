use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

async fn flow_await_output_call_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:15:10 flow_await_output_call_leaf");
    n
}

// Pending once (flow_await_output_call_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_call_held(n: i64) -> i64 {
    let _a = p("fixture.rs:21:10 flow_await_output_call_held");
    let _y = flow_await_output_call_Yield { ready: false }.await;
    n
}

fn flow_await_output_call_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:27:4 flow_await_output_call_block_on");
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
        let _a = p("fixture.rs:45:8 flow_await_output_call_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:55:8 ctx_call_e");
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
    sink(r);
}

pub fn flow_await_output_call() {
    let _a = p("fixture.rs:70:8 flow_await_output_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

async fn flow_await_output_generic_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:76:10 flow_await_output_generic_leaf");
    n
}

// Pending once (flow_await_output_generic_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_generic_held(n: i64) -> i64 {
    let _a = p("fixture.rs:82:10 flow_await_output_generic_held");
    let _y = flow_await_output_generic_Yield { ready: false }.await;
    n
}

fn flow_await_output_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:88:4 flow_await_output_generic_block_on");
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
        let _a = p("fixture.rs:106:8 flow_await_output_generic_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_generic() {
    let _a = p("fixture.rs:116:8 flow_await_output_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:122:8 ctx_gen_e");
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
    sink(r);
}

pub fn flow_await_output_file() {
    let _a = p("fixture.rs:138:8 flow_await_output_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_await_output_pkg() {
    let _a = p("fixture.rs:144:8 flow_await_output_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

async fn flow_await_output_closure_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:150:10 flow_await_output_closure_leaf");
    n
}

// Pending once (flow_await_output_closure_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_closure_held(n: i64) -> i64 {
    let _a = p("fixture.rs:156:10 flow_await_output_closure_held");
    let _y = flow_await_output_closure_Yield { ready: false }.await;
    n
}

fn flow_await_output_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:162:4 flow_await_output_closure_block_on");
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
        let _a = p("fixture.rs:180:8 flow_await_output_closure_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_closure() {
    let _a = p("fixture.rs:190:8 flow_await_output_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:193:18 closure");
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
        sink(r);
    };
    ctx_cl();
}

async fn flow_await_output_iface_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:210:10 flow_await_output_iface_leaf");
    n
}

// Pending once (flow_await_output_iface_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_iface_held(n: i64) -> i64 {
    let _a = p("fixture.rs:216:10 flow_await_output_iface_held");
    let _y = flow_await_output_iface_Yield { ready: false }.await;
    n
}

fn flow_await_output_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:222:4 flow_await_output_iface_block_on");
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
        let _a = p("fixture.rs:240:8 flow_await_output_iface_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

trait CtxRunnerE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:257:8 CtxImplE::run");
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
        sink(r);
    }
}

pub fn flow_await_output_iface() {
    let _a = p("fixture.rs:273:8 flow_await_output_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

async fn flow_await_output_field_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:280:10 flow_await_output_field_leaf");
    n
}

// Pending once (flow_await_output_field_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_field_held(n: i64) -> i64 {
    let _a = p("fixture.rs:286:10 flow_await_output_field_held");
    let _y = flow_await_output_field_Yield { ready: false }.await;
    n
}

fn flow_await_output_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:292:4 flow_await_output_field_block_on");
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
        let _a = p("fixture.rs:310:8 flow_await_output_field_Yield_poll");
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

pub fn flow_await_output_field() {
    let _a = p("fixture.rs:324:8 flow_await_output_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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
    sink(r);
}

async fn flow_await_output_elem_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:343:10 flow_await_output_elem_leaf");
    n
}

// Pending once (flow_await_output_elem_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_elem_held(n: i64) -> i64 {
    let _a = p("fixture.rs:349:10 flow_await_output_elem_held");
    let _y = flow_await_output_elem_Yield { ready: false }.await;
    n
}

fn flow_await_output_elem_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:355:4 flow_await_output_elem_block_on");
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
        let _a = p("fixture.rs:373:8 flow_await_output_elem_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_elem() {
    let _a = p("fixture.rs:383:8 flow_await_output_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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
    sink(r);
}

async fn flow_await_output_ref_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:401:10 flow_await_output_ref_leaf");
    n
}

// Pending once (flow_await_output_ref_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_ref_held(n: i64) -> i64 {
    let _a = p("fixture.rs:407:10 flow_await_output_ref_held");
    let _y = flow_await_output_ref_Yield { ready: false }.await;
    n
}

fn flow_await_output_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:413:4 flow_await_output_ref_block_on");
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
        let _a = p("fixture.rs:431:8 flow_await_output_ref_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:441:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_await_output_ref() {
    let _a = p("fixture.rs:446:8 flow_await_output_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
    sink(r);
}

async fn ctrl_1_call_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:465:10 ctrl_1_call_leaf");
    n
}

// Pending once (ctrl_1_call_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_call_held(n: i64) -> i64 {
    let _a = p("fixture.rs:471:10 ctrl_1_call_held");
    let _y = ctrl_1_call_Yield { ready: false }.await;
    n
}

fn ctrl_1_call_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:477:4 ctrl_1_call_block_on");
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
        let _a = p("fixture.rs:495:8 ctrl_1_call_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:505:8 ctx_call_c");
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
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:520:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

async fn ctrl_1_generic_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:526:10 ctrl_1_generic_leaf");
    n
}

// Pending once (ctrl_1_generic_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_generic_held(n: i64) -> i64 {
    let _a = p("fixture.rs:532:10 ctrl_1_generic_held");
    let _y = ctrl_1_generic_Yield { ready: false }.await;
    n
}

fn ctrl_1_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:538:4 ctrl_1_generic_block_on");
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
        let _a = p("fixture.rs:556:8 ctrl_1_generic_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:566:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:572:8 ctx_gen_c");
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
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:588:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:594:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

async fn ctrl_1_closure_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:600:10 ctrl_1_closure_leaf");
    n
}

// Pending once (ctrl_1_closure_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_closure_held(n: i64) -> i64 {
    let _a = p("fixture.rs:606:10 ctrl_1_closure_held");
    let _y = ctrl_1_closure_Yield { ready: false }.await;
    n
}

fn ctrl_1_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:612:4 ctrl_1_closure_block_on");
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
        let _a = p("fixture.rs:630:8 ctrl_1_closure_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:640:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:643:18 closure");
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
        sink(r);
    };
    ctx_cl();
}

async fn ctrl_1_iface_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:660:10 ctrl_1_iface_leaf");
    n
}

// Pending once (ctrl_1_iface_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_iface_held(n: i64) -> i64 {
    let _a = p("fixture.rs:666:10 ctrl_1_iface_held");
    let _y = ctrl_1_iface_Yield { ready: false }.await;
    n
}

fn ctrl_1_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:672:4 ctrl_1_iface_block_on");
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
        let _a = p("fixture.rs:690:8 ctrl_1_iface_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

trait CtxRunnerC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:707:8 CtxImplC::run");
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
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:723:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

async fn ctrl_1_field_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:730:10 ctrl_1_field_leaf");
    n
}

// Pending once (ctrl_1_field_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_field_held(n: i64) -> i64 {
    let _a = p("fixture.rs:736:10 ctrl_1_field_held");
    let _y = ctrl_1_field_Yield { ready: false }.await;
    n
}

fn ctrl_1_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:742:4 ctrl_1_field_block_on");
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
        let _a = p("fixture.rs:760:8 ctrl_1_field_Yield_poll");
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

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:774:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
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
    sink(r);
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

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:833:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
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
    sink(r);
}

async fn ctrl_1_ref_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:851:10 ctrl_1_ref_leaf");
    n
}

// Pending once (ctrl_1_ref_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_ref_held(n: i64) -> i64 {
    let _a = p("fixture.rs:857:10 ctrl_1_ref_held");
    let _y = ctrl_1_ref_Yield { ready: false }.await;
    n
}

fn ctrl_1_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:863:4 ctrl_1_ref_block_on");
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
        let _a = p("fixture.rs:881:8 ctrl_1_ref_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:891:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:896:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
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
    sink(r);
}

async fn flow_await_output_string_call_leaf(n: String) -> String {
    let _a = p("fixture.rs:915:10 flow_await_output_string_call_leaf");
    n
}

// Pending once (flow_await_output_string_call_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_call_held(n: String) -> String {
    let _a = p("fixture.rs:921:10 flow_await_output_string_call_held");
    let _y = flow_await_output_string_call_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_call_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:927:4 flow_await_output_string_call_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_call_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_call_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:945:8 flow_await_output_string_call_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:955:8 ctx_call_se");
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let unused = flow_await_output_string_call_leaf(u);
    let fut = async move {
        let one = flow_await_output_string_call_leaf(a).await;
        let two = flow_await_output_string_call_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_string_call_block_on(fut);
    sink_string(r);
}

pub fn flow_await_output_string_call() {
    let _a = p("fixture.rs:970:8 flow_await_output_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

async fn flow_await_output_string_generic_leaf(n: String) -> String {
    let _a = p("fixture.rs:976:10 flow_await_output_string_generic_leaf");
    n
}

// Pending once (flow_await_output_string_generic_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_generic_held(n: String) -> String {
    let _a = p("fixture.rs:982:10 flow_await_output_string_generic_held");
    let _y = flow_await_output_string_generic_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:988:4 flow_await_output_string_generic_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_generic_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_generic_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1006:8 flow_await_output_string_generic_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_string_generic() {
    let _a = p("fixture.rs:1016:8 flow_await_output_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1022:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let unused = flow_await_output_string_generic_leaf(u);
    let fut = async move {
        let one = flow_await_output_string_generic_leaf(a).await;
        let two = flow_await_output_string_generic_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_string_generic_block_on(fut);
    sink_string(r);
}

pub fn flow_await_output_string_file() {
    let _a = p("fixture.rs:1038:8 flow_await_output_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_await_output_string_pkg() {
    let _a = p("fixture.rs:1044:8 flow_await_output_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

async fn flow_await_output_string_closure_leaf(n: String) -> String {
    let _a = p("fixture.rs:1050:10 flow_await_output_string_closure_leaf");
    n
}

// Pending once (flow_await_output_string_closure_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_closure_held(n: String) -> String {
    let _a = p("fixture.rs:1056:10 flow_await_output_string_closure_held");
    let _y = flow_await_output_string_closure_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1062:4 flow_await_output_string_closure_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_closure_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_closure_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1080:8 flow_await_output_string_closure_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_string_closure() {
    let _a = p("fixture.rs:1090:8 flow_await_output_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1093:18 closure");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let unused = flow_await_output_string_closure_leaf(u);
        let fut = async move {
            let one = flow_await_output_string_closure_leaf(a).await;
            let two = flow_await_output_string_closure_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_string_closure_block_on(fut);
        sink_string(r);
    };
    ctx_cl();
}

async fn flow_await_output_string_iface_leaf(n: String) -> String {
    let _a = p("fixture.rs:1110:10 flow_await_output_string_iface_leaf");
    n
}

// Pending once (flow_await_output_string_iface_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_iface_held(n: String) -> String {
    let _a = p("fixture.rs:1116:10 flow_await_output_string_iface_held");
    let _y = flow_await_output_string_iface_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1122:4 flow_await_output_string_iface_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_iface_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_iface_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1140:8 flow_await_output_string_iface_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1157:8 CtxImplSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let unused = flow_await_output_string_iface_leaf(u);
        let fut = async move {
            let one = flow_await_output_string_iface_leaf(a).await;
            let two = flow_await_output_string_iface_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_string_iface_block_on(fut);
        sink_string(r);
    }
}

pub fn flow_await_output_string_iface() {
    let _a = p("fixture.rs:1173:8 flow_await_output_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

async fn flow_await_output_string_field_leaf(n: String) -> String {
    let _a = p("fixture.rs:1180:10 flow_await_output_string_field_leaf");
    n
}

// Pending once (flow_await_output_string_field_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_field_held(n: String) -> String {
    let _a = p("fixture.rs:1186:10 flow_await_output_string_field_held");
    let _y = flow_await_output_string_field_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1192:4 flow_await_output_string_field_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_field_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_field_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1210:8 flow_await_output_string_field_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

struct CtxBoxSE {
    f: String,
}

pub fn flow_await_output_string_field() {
    let _a = p("fixture.rs:1224:8 flow_await_output_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let unused = flow_await_output_string_field_leaf(u);
    let fut = async move {
        let one = flow_await_output_string_field_leaf(a).await;
        let two = flow_await_output_string_field_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_string_field_block_on(fut);
    sink_string(r);
}

async fn flow_await_output_string_elem_leaf(n: String) -> String {
    let _a = p("fixture.rs:1243:10 flow_await_output_string_elem_leaf");
    n
}

// Pending once (flow_await_output_string_elem_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_elem_held(n: String) -> String {
    let _a = p("fixture.rs:1249:10 flow_await_output_string_elem_held");
    let _y = flow_await_output_string_elem_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_elem_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1255:4 flow_await_output_string_elem_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_elem_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_elem_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1273:8 flow_await_output_string_elem_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_string_elem() {
    let _a = p("fixture.rs:1283:8 flow_await_output_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let unused = flow_await_output_string_elem_leaf(u);
    let fut = async move {
        let one = flow_await_output_string_elem_leaf(a).await;
        let two = flow_await_output_string_elem_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_string_elem_block_on(fut);
    sink_string(r);
}

async fn flow_await_output_string_ref_leaf(n: String) -> String {
    let _a = p("fixture.rs:1301:10 flow_await_output_string_ref_leaf");
    n
}

// Pending once (flow_await_output_string_ref_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_ref_held(n: String) -> String {
    let _a = p("fixture.rs:1307:10 flow_await_output_string_ref_held");
    let _y = flow_await_output_string_ref_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1313:4 flow_await_output_string_ref_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_ref_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_ref_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1331:8 flow_await_output_string_ref_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1341:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_await_output_string_ref() {
    let _a = p("fixture.rs:1346:8 flow_await_output_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = ctx_src;
    let b: String = "c20".to_string();
    let u: String = "c30".to_string();
    let unused = flow_await_output_string_ref_leaf(u);
    let fut = async move {
        let one = flow_await_output_string_ref_leaf(a).await;
        let two = flow_await_output_string_ref_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = flow_await_output_string_ref_block_on(fut);
    sink_string(r);
}

async fn ctrl_2_call_leaf(n: String) -> String {
    let _a = p("fixture.rs:1365:10 ctrl_2_call_leaf");
    n
}

// Pending once (ctrl_2_call_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_call_held(n: String) -> String {
    let _a = p("fixture.rs:1371:10 ctrl_2_call_held");
    let _y = ctrl_2_call_Yield { ready: false }.await;
    n
}

fn ctrl_2_call_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1377:4 ctrl_2_call_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_call_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_call_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1395:8 ctrl_2_call_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:1405:8 ctx_call_sc");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let unused = ctrl_2_call_leaf(u);
    let fut = async move {
        let one = ctrl_2_call_leaf(a).await;
        let two = ctrl_2_call_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_2_call_block_on(fut);
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:1420:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

async fn ctrl_2_generic_leaf(n: String) -> String {
    let _a = p("fixture.rs:1426:10 ctrl_2_generic_leaf");
    n
}

// Pending once (ctrl_2_generic_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_generic_held(n: String) -> String {
    let _a = p("fixture.rs:1432:10 ctrl_2_generic_held");
    let _y = ctrl_2_generic_Yield { ready: false }.await;
    n
}

fn ctrl_2_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1438:4 ctrl_2_generic_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_generic_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_generic_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1456:8 ctrl_2_generic_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:1466:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:1472:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let unused = ctrl_2_generic_leaf(u);
    let fut = async move {
        let one = ctrl_2_generic_leaf(a).await;
        let two = ctrl_2_generic_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_2_generic_block_on(fut);
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:1488:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:1494:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

async fn ctrl_2_closure_leaf(n: String) -> String {
    let _a = p("fixture.rs:1500:10 ctrl_2_closure_leaf");
    n
}

// Pending once (ctrl_2_closure_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_closure_held(n: String) -> String {
    let _a = p("fixture.rs:1506:10 ctrl_2_closure_held");
    let _y = ctrl_2_closure_Yield { ready: false }.await;
    n
}

fn ctrl_2_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1512:4 ctrl_2_closure_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_closure_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_closure_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1530:8 ctrl_2_closure_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:1540:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:1543:18 closure");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let unused = ctrl_2_closure_leaf(u);
        let fut = async move {
            let one = ctrl_2_closure_leaf(a).await;
            let two = ctrl_2_closure_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_2_closure_block_on(fut);
        sink_string(r);
    };
    ctx_cl();
}

async fn ctrl_2_iface_leaf(n: String) -> String {
    let _a = p("fixture.rs:1560:10 ctrl_2_iface_leaf");
    n
}

// Pending once (ctrl_2_iface_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_iface_held(n: String) -> String {
    let _a = p("fixture.rs:1566:10 ctrl_2_iface_held");
    let _y = ctrl_2_iface_Yield { ready: false }.await;
    n
}

fn ctrl_2_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1572:4 ctrl_2_iface_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_iface_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_iface_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1590:8 ctrl_2_iface_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1607:8 CtxImplSC::run");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let unused = ctrl_2_iface_leaf(u);
        let fut = async move {
            let one = ctrl_2_iface_leaf(a).await;
            let two = ctrl_2_iface_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_2_iface_block_on(fut);
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:1623:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

async fn ctrl_2_field_leaf(n: String) -> String {
    let _a = p("fixture.rs:1630:10 ctrl_2_field_leaf");
    n
}

// Pending once (ctrl_2_field_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_field_held(n: String) -> String {
    let _a = p("fixture.rs:1636:10 ctrl_2_field_held");
    let _y = ctrl_2_field_Yield { ready: false }.await;
    n
}

fn ctrl_2_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1642:4 ctrl_2_field_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_field_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_field_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1660:8 ctrl_2_field_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:1674:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let unused = ctrl_2_field_leaf(u);
    let fut = async move {
        let one = ctrl_2_field_leaf(a).await;
        let two = ctrl_2_field_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_2_field_block_on(fut);
    sink_string(r);
}

async fn ctrl_2_elem_leaf(n: String) -> String {
    let _a = p("fixture.rs:1693:10 ctrl_2_elem_leaf");
    n
}

// Pending once (ctrl_2_elem_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_elem_held(n: String) -> String {
    let _a = p("fixture.rs:1699:10 ctrl_2_elem_held");
    let _y = ctrl_2_elem_Yield { ready: false }.await;
    n
}

fn ctrl_2_elem_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1705:4 ctrl_2_elem_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_elem_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_elem_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1723:8 ctrl_2_elem_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:1733:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let unused = ctrl_2_elem_leaf(u);
    let fut = async move {
        let one = ctrl_2_elem_leaf(a).await;
        let two = ctrl_2_elem_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_2_elem_block_on(fut);
    sink_string(r);
}

async fn ctrl_2_ref_leaf(n: String) -> String {
    let _a = p("fixture.rs:1751:10 ctrl_2_ref_leaf");
    n
}

// Pending once (ctrl_2_ref_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_ref_held(n: String) -> String {
    let _a = p("fixture.rs:1757:10 ctrl_2_ref_held");
    let _y = ctrl_2_ref_Yield { ready: false }.await;
    n
}

fn ctrl_2_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1763:4 ctrl_2_ref_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_ref_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_ref_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1781:8 ctrl_2_ref_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:1791:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:1796:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let u: String = ctx_src;
    let unused = ctrl_2_ref_leaf(u);
    let fut = async move {
        let one = ctrl_2_ref_leaf(a).await;
        let two = ctrl_2_ref_held(b).await;
        if crate::rt::d() { one } else { two }
    };
    let r = ctrl_2_ref_block_on(fut);
    sink_string(r);
}
