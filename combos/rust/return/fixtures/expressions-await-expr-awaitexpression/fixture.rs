use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, source};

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

pub fn ctx_call_e(ctx_src: i64) -> i64 {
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
    r
}

pub fn flow_await_output_call() {
    let _a = p("fixture.rs:70:8 flow_await_output_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

async fn flow_await_output_generic_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:77:10 flow_await_output_generic_leaf");
    n
}

// Pending once (flow_await_output_generic_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_generic_held(n: i64) -> i64 {
    let _a = p("fixture.rs:83:10 flow_await_output_generic_held");
    let _y = flow_await_output_generic_Yield { ready: false }.await;
    n
}

fn flow_await_output_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:89:4 flow_await_output_generic_block_on");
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
        let _a = p("fixture.rs:107:8 flow_await_output_generic_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_generic() {
    let _a = p("fixture.rs:117:8 flow_await_output_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:124:8 ctx_gen_e");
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

pub fn flow_await_output_file() {
    let _a = p("fixture.rs:140:8 flow_await_output_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_await_output_pkg() {
    let _a = p("fixture.rs:147:8 flow_await_output_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

async fn flow_await_output_closure_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:154:10 flow_await_output_closure_leaf");
    n
}

// Pending once (flow_await_output_closure_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_closure_held(n: i64) -> i64 {
    let _a = p("fixture.rs:160:10 flow_await_output_closure_held");
    let _y = flow_await_output_closure_Yield { ready: false }.await;
    n
}

fn flow_await_output_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:166:4 flow_await_output_closure_block_on");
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
        let _a = p("fixture.rs:184:8 flow_await_output_closure_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_closure() {
    let _a = p("fixture.rs:194:8 flow_await_output_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:197:18 closure");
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
    let _a = p("fixture.rs:215:10 flow_await_output_iface_leaf");
    n
}

// Pending once (flow_await_output_iface_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_iface_held(n: i64) -> i64 {
    let _a = p("fixture.rs:221:10 flow_await_output_iface_held");
    let _y = flow_await_output_iface_Yield { ready: false }.await;
    n
}

fn flow_await_output_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:227:4 flow_await_output_iface_block_on");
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
        let _a = p("fixture.rs:245:8 flow_await_output_iface_Yield_poll");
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
        let _a = p("fixture.rs:262:8 CtxImplE::run");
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
    let _a = p("fixture.rs:278:8 flow_await_output_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

async fn flow_await_output_field_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:286:10 flow_await_output_field_leaf");
    n
}

// Pending once (flow_await_output_field_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_field_held(n: i64) -> i64 {
    let _a = p("fixture.rs:292:10 flow_await_output_field_held");
    let _y = flow_await_output_field_Yield { ready: false }.await;
    n
}

fn flow_await_output_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:298:4 flow_await_output_field_block_on");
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
        let _a = p("fixture.rs:316:8 flow_await_output_field_Yield_poll");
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
        let _a = p("fixture.rs:331:8 CtxBoxE::run");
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
    let _a = p("fixture.rs:347:8 flow_await_output_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

async fn flow_await_output_elem_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:356:10 flow_await_output_elem_leaf");
    n
}

// Pending once (flow_await_output_elem_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_elem_held(n: i64) -> i64 {
    let _a = p("fixture.rs:362:10 flow_await_output_elem_held");
    let _y = flow_await_output_elem_Yield { ready: false }.await;
    n
}

fn flow_await_output_elem_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:368:4 flow_await_output_elem_block_on");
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
        let _a = p("fixture.rs:386:8 flow_await_output_elem_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:396:8 ctx_elem_e");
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
    let _a = p("fixture.rs:411:8 flow_await_output_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

async fn flow_await_output_ref_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:419:10 flow_await_output_ref_leaf");
    n
}

// Pending once (flow_await_output_ref_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_ref_held(n: i64) -> i64 {
    let _a = p("fixture.rs:425:10 flow_await_output_ref_held");
    let _y = flow_await_output_ref_Yield { ready: false }.await;
    n
}

fn flow_await_output_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:431:4 flow_await_output_ref_block_on");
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
        let _a = p("fixture.rs:449:8 flow_await_output_ref_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:459:8 ctx_out_e");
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
    let _a = p("fixture.rs:474:8 flow_await_output_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

async fn ctrl_1_call_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:483:10 ctrl_1_call_leaf");
    n
}

// Pending once (ctrl_1_call_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_call_held(n: i64) -> i64 {
    let _a = p("fixture.rs:489:10 ctrl_1_call_held");
    let _y = ctrl_1_call_Yield { ready: false }.await;
    n
}

fn ctrl_1_call_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:495:4 ctrl_1_call_block_on");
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
        let _a = p("fixture.rs:513:8 ctrl_1_call_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:523:8 ctx_call_c");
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
    let _a = p("fixture.rs:538:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

async fn ctrl_1_generic_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:545:10 ctrl_1_generic_leaf");
    n
}

// Pending once (ctrl_1_generic_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_generic_held(n: i64) -> i64 {
    let _a = p("fixture.rs:551:10 ctrl_1_generic_held");
    let _y = ctrl_1_generic_Yield { ready: false }.await;
    n
}

fn ctrl_1_generic_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:557:4 ctrl_1_generic_block_on");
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
        let _a = p("fixture.rs:575:8 ctrl_1_generic_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:585:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:592:8 ctx_gen_c");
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

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:608:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:615:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

async fn ctrl_1_closure_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:622:10 ctrl_1_closure_leaf");
    n
}

// Pending once (ctrl_1_closure_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_closure_held(n: i64) -> i64 {
    let _a = p("fixture.rs:628:10 ctrl_1_closure_held");
    let _y = ctrl_1_closure_Yield { ready: false }.await;
    n
}

fn ctrl_1_closure_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:634:4 ctrl_1_closure_block_on");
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
        let _a = p("fixture.rs:652:8 ctrl_1_closure_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:662:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:665:18 closure");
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
    let _a = p("fixture.rs:683:10 ctrl_1_iface_leaf");
    n
}

// Pending once (ctrl_1_iface_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_iface_held(n: i64) -> i64 {
    let _a = p("fixture.rs:689:10 ctrl_1_iface_held");
    let _y = ctrl_1_iface_Yield { ready: false }.await;
    n
}

fn ctrl_1_iface_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:695:4 ctrl_1_iface_block_on");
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
        let _a = p("fixture.rs:713:8 ctrl_1_iface_Yield_poll");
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
        let _a = p("fixture.rs:730:8 CtxImplC::run");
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
    let _a = p("fixture.rs:746:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

async fn ctrl_1_field_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:754:10 ctrl_1_field_leaf");
    n
}

// Pending once (ctrl_1_field_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_field_held(n: i64) -> i64 {
    let _a = p("fixture.rs:760:10 ctrl_1_field_held");
    let _y = ctrl_1_field_Yield { ready: false }.await;
    n
}

fn ctrl_1_field_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:766:4 ctrl_1_field_block_on");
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
        let _a = p("fixture.rs:784:8 ctrl_1_field_Yield_poll");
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
        let _a = p("fixture.rs:799:8 CtxBoxC::run");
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
    let _a = p("fixture.rs:815:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

async fn ctrl_1_elem_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:824:10 ctrl_1_elem_leaf");
    n
}

// Pending once (ctrl_1_elem_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_elem_held(n: i64) -> i64 {
    let _a = p("fixture.rs:830:10 ctrl_1_elem_held");
    let _y = ctrl_1_elem_Yield { ready: false }.await;
    n
}

fn ctrl_1_elem_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:836:4 ctrl_1_elem_block_on");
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
        let _a = p("fixture.rs:854:8 ctrl_1_elem_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:864:8 ctx_elem_c");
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
    let _a = p("fixture.rs:879:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

async fn ctrl_1_ref_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:887:10 ctrl_1_ref_leaf");
    n
}

// Pending once (ctrl_1_ref_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_ref_held(n: i64) -> i64 {
    let _a = p("fixture.rs:893:10 ctrl_1_ref_held");
    let _y = ctrl_1_ref_Yield { ready: false }.await;
    n
}

fn ctrl_1_ref_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:899:4 ctrl_1_ref_block_on");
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
        let _a = p("fixture.rs:917:8 ctrl_1_ref_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:927:8 ctx_out_c");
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
    let _a = p("fixture.rs:942:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

async fn flow_await_output_bound_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:951:10 flow_await_output_bound_leaf");
    n
}

// Pending once (flow_await_output_bound_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_bound_held(n: i64) -> i64 {
    let _a = p("fixture.rs:957:10 flow_await_output_bound_held");
    let _y = flow_await_output_bound_Yield { ready: false }.await;
    n
}

fn flow_await_output_bound_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:963:4 flow_await_output_bound_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_bound_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_bound_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:981:8 flow_await_output_bound_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_bound() {
    let _a = p("fixture.rs:991:8 flow_await_output_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_e(&CtxBoundImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:998:4 ctx_bound_e");
    ctx_r.run(ctx_p)
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1010:8 CtxBoundImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let unused = flow_await_output_bound_leaf(u);
        let fut = async move {
            let one = flow_await_output_bound_leaf(a).await;
            let two = flow_await_output_bound_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_bound_block_on(fut);
        r
    }
}

async fn flow_await_output_impl_arg_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:1026:10 flow_await_output_impl_arg_leaf");
    n
}

// Pending once (flow_await_output_impl_arg_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_impl_arg_held(n: i64) -> i64 {
    let _a = p("fixture.rs:1032:10 flow_await_output_impl_arg_held");
    let _y = flow_await_output_impl_arg_Yield { ready: false }.await;
    n
}

fn flow_await_output_impl_arg_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1038:4 flow_await_output_impl_arg_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_impl_arg_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_impl_arg_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1056:8 flow_await_output_impl_arg_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_impl_arg() {
    let _a = p("fixture.rs:1066:8 flow_await_output_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_e(&CtxImplArgImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1073:4 ctx_implarg_e");
    ctx_r.run(ctx_p)
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1085:8 CtxImplArgImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let unused = flow_await_output_impl_arg_leaf(u);
        let fut = async move {
            let one = flow_await_output_impl_arg_leaf(a).await;
            let two = flow_await_output_impl_arg_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_impl_arg_block_on(fut);
        r
    }
}

async fn flow_await_output_impl_ret_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:1101:10 flow_await_output_impl_ret_leaf");
    n
}

// Pending once (flow_await_output_impl_ret_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_impl_ret_held(n: i64) -> i64 {
    let _a = p("fixture.rs:1107:10 flow_await_output_impl_ret_held");
    let _y = flow_await_output_impl_ret_Yield { ready: false }.await;
    n
}

fn flow_await_output_impl_ret_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1113:4 flow_await_output_impl_ret_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_impl_ret_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_impl_ret_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1131:8 flow_await_output_impl_ret_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_impl_ret() {
    let _a = p("fixture.rs:1141:8 flow_await_output_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1149:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1161:8 CtxMakeImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let unused = flow_await_output_impl_ret_leaf(u);
        let fut = async move {
            let one = flow_await_output_impl_ret_leaf(a).await;
            let two = flow_await_output_impl_ret_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_impl_ret_block_on(fut);
        r
    }
}

async fn flow_await_output_bound_dyn_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:1177:10 flow_await_output_bound_dyn_leaf");
    n
}

// Pending once (flow_await_output_bound_dyn_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_bound_dyn_held(n: i64) -> i64 {
    let _a = p("fixture.rs:1183:10 flow_await_output_bound_dyn_held");
    let _y = flow_await_output_bound_dyn_Yield { ready: false }.await;
    n
}

fn flow_await_output_bound_dyn_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1189:4 flow_await_output_bound_dyn_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_bound_dyn_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_bound_dyn_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1207:8 flow_await_output_bound_dyn_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn flow_await_output_bound_dyn() {
    let _a = p("fixture.rs:1217:8 flow_await_output_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_e(&CtxDynImplE, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1224:4 ctx_dynarg_e");
    ctx_r.run(ctx_p)
}

trait CtxDynE {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1236:8 CtxDynImplE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let unused = flow_await_output_bound_dyn_leaf(u);
        let fut = async move {
            let one = flow_await_output_bound_dyn_leaf(a).await;
            let two = flow_await_output_bound_dyn_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_bound_dyn_block_on(fut);
        r
    }
}

async fn ctrl_1_bound_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:1252:10 ctrl_1_bound_leaf");
    n
}

// Pending once (ctrl_1_bound_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_bound_held(n: i64) -> i64 {
    let _a = p("fixture.rs:1258:10 ctrl_1_bound_held");
    let _y = ctrl_1_bound_Yield { ready: false }.await;
    n
}

fn ctrl_1_bound_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1264:4 ctrl_1_bound_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_bound_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_bound_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1282:8 ctrl_1_bound_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1292:8 ctrl_1_bound");
    let ctx_s = source();
    let ctx_r = ctx_bound_c(&CtxBoundImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1299:4 ctx_bound_c");
    ctx_r.run(ctx_p)
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1311:8 CtxBoundImplC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let unused = ctrl_1_bound_leaf(u);
        let fut = async move {
            let one = ctrl_1_bound_leaf(a).await;
            let two = ctrl_1_bound_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_1_bound_block_on(fut);
        r
    }
}

async fn ctrl_1_impl_arg_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:1327:10 ctrl_1_impl_arg_leaf");
    n
}

// Pending once (ctrl_1_impl_arg_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_impl_arg_held(n: i64) -> i64 {
    let _a = p("fixture.rs:1333:10 ctrl_1_impl_arg_held");
    let _y = ctrl_1_impl_arg_Yield { ready: false }.await;
    n
}

fn ctrl_1_impl_arg_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1339:4 ctrl_1_impl_arg_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_impl_arg_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_impl_arg_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1357:8 ctrl_1_impl_arg_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1367:8 ctrl_1_impl_arg");
    let ctx_s = source();
    let ctx_r = ctx_implarg_c(&CtxImplArgImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1374:4 ctx_implarg_c");
    ctx_r.run(ctx_p)
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1386:8 CtxImplArgImplC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let unused = ctrl_1_impl_arg_leaf(u);
        let fut = async move {
            let one = ctrl_1_impl_arg_leaf(a).await;
            let two = ctrl_1_impl_arg_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_1_impl_arg_block_on(fut);
        r
    }
}

async fn ctrl_1_impl_ret_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:1402:10 ctrl_1_impl_ret_leaf");
    n
}

// Pending once (ctrl_1_impl_ret_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_impl_ret_held(n: i64) -> i64 {
    let _a = p("fixture.rs:1408:10 ctrl_1_impl_ret_held");
    let _y = ctrl_1_impl_ret_Yield { ready: false }.await;
    n
}

fn ctrl_1_impl_ret_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1414:4 ctrl_1_impl_ret_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_impl_ret_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_impl_ret_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1432:8 ctrl_1_impl_ret_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1442:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1450:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1462:8 CtxMakeImplC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let unused = ctrl_1_impl_ret_leaf(u);
        let fut = async move {
            let one = ctrl_1_impl_ret_leaf(a).await;
            let two = ctrl_1_impl_ret_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_1_impl_ret_block_on(fut);
        r
    }
}

async fn ctrl_1_bound_dyn_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:1478:10 ctrl_1_bound_dyn_leaf");
    n
}

// Pending once (ctrl_1_bound_dyn_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_bound_dyn_held(n: i64) -> i64 {
    let _a = p("fixture.rs:1484:10 ctrl_1_bound_dyn_held");
    let _y = ctrl_1_bound_dyn_Yield { ready: false }.await;
    n
}

fn ctrl_1_bound_dyn_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:1490:4 ctrl_1_bound_dyn_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_bound_dyn_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_bound_dyn_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:1508:8 ctrl_1_bound_dyn_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1518:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    let ctx_r = ctx_dynarg_c(&CtxDynImplC, ctx_s);
    sink(ctx_r);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) -> i64 {
    let _a = p("fixture.rs:1525:4 ctx_dynarg_c");
    ctx_r.run(ctx_p)
}

trait CtxDynC {
    fn run(&self, ctx_src: i64) -> i64;
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) -> i64 {
        let _a = p("fixture.rs:1537:8 CtxDynImplC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let unused = ctrl_1_bound_dyn_leaf(u);
        let fut = async move {
            let one = ctrl_1_bound_dyn_leaf(a).await;
            let two = ctrl_1_bound_dyn_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_1_bound_dyn_block_on(fut);
        r
    }
}
