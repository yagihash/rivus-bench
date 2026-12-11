use crate::rt::{p, t};

pub fn fixture() {
    let _a = p("fixture.rs:3:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{d, sink, sink_string, source, source_string};

async fn flow_await_output_any_downcast_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:12:10 flow_await_output_any_downcast_leaf");
    n
}

// Pending once (flow_await_output_any_downcast_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_any_downcast_held(n: i64) -> i64 {
    let _a = p("fixture.rs:18:10 flow_await_output_any_downcast_held");
    let _y = flow_await_output_any_downcast_Yield { ready: false }.await;
    n
}

fn flow_await_output_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:24:4 flow_await_output_any_downcast_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_any_downcast_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_any_downcast_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:42:8 flow_await_output_any_downcast_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

type CtxFne = Box<dyn Fn(i64)>;

pub fn flow_await_output_any_downcast() {
    let _a = p("fixture.rs:54:8 flow_await_output_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFne = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:57:34 closure");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let unused = flow_await_output_any_downcast_leaf(u);
        let fut = async move {
            let one = flow_await_output_any_downcast_leaf(a).await;
            let two = flow_await_output_any_downcast_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_any_downcast_block_on(fut);
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFne>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

async fn flow_await_output_any_method_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:78:10 flow_await_output_any_method_leaf");
    n
}

// Pending once (flow_await_output_any_method_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_any_method_held(n: i64) -> i64 {
    let _a = p("fixture.rs:84:10 flow_await_output_any_method_held");
    let _y = flow_await_output_any_method_Yield { ready: false }.await;
    n
}

fn flow_await_output_any_method_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:90:4 flow_await_output_any_method_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_any_method_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_any_method_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:108:8 flow_await_output_any_method_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

struct CtxObjE;

impl CtxObjE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:121:8 CtxObjE::run");
        let a: i64 = ctx_src;
        let b: i64 = 20;
        let u: i64 = 30;
        let unused = flow_await_output_any_method_leaf(u);
        let fut = async move {
            let one = flow_await_output_any_method_leaf(a).await;
            let two = flow_await_output_any_method_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_any_method_block_on(fut);
        sink(r);
    }
}

pub fn flow_await_output_any_method() {
    let _a = p("fixture.rs:137:8 flow_await_output_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjE);
    let ctx_d = ctx_a.downcast::<CtxObjE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

async fn ctrl_1_any_downcast_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:146:10 ctrl_1_any_downcast_leaf");
    n
}

// Pending once (ctrl_1_any_downcast_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_any_downcast_held(n: i64) -> i64 {
    let _a = p("fixture.rs:152:10 ctrl_1_any_downcast_held");
    let _y = ctrl_1_any_downcast_Yield { ready: false }.await;
    n
}

fn ctrl_1_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:158:4 ctrl_1_any_downcast_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_any_downcast_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_any_downcast_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:176:8 ctrl_1_any_downcast_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

type CtxFnc = Box<dyn Fn(i64)>;

pub fn ctrl_1_any_downcast() {
    let _a = p("fixture.rs:188:8 ctrl_1_any_downcast");
    let ctx_s = source();
    let ctx_b: CtxFnc = Box::new(|ctx_src: i64| {
        let _a = p("fixture.rs:191:34 closure");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let unused = ctrl_1_any_downcast_leaf(u);
        let fut = async move {
            let one = ctrl_1_any_downcast_leaf(a).await;
            let two = ctrl_1_any_downcast_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_1_any_downcast_block_on(fut);
        sink(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnc>();
    let ctx_f: &Box<dyn Fn(i64)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

async fn ctrl_1_any_method_leaf(n: i64) -> i64 {
    let _a = p("fixture.rs:212:10 ctrl_1_any_method_leaf");
    n
}

// Pending once (ctrl_1_any_method_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_1_any_method_held(n: i64) -> i64 {
    let _a = p("fixture.rs:218:10 ctrl_1_any_method_held");
    let _y = ctrl_1_any_method_Yield { ready: false }.await;
    n
}

fn ctrl_1_any_method_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:224:4 ctrl_1_any_method_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_1_any_method_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_1_any_method_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:242:8 ctrl_1_any_method_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

struct CtxObjC;

impl CtxObjC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:255:8 CtxObjC::run");
        let a: i64 = 10;
        let b: i64 = 20;
        let u: i64 = ctx_src;
        let unused = ctrl_1_any_method_leaf(u);
        let fut = async move {
            let one = ctrl_1_any_method_leaf(a).await;
            let two = ctrl_1_any_method_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_1_any_method_block_on(fut);
        sink(r);
    }
}

pub fn ctrl_1_any_method() {
    let _a = p("fixture.rs:271:8 ctrl_1_any_method");
    let ctx_s = source();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjC);
    let ctx_d = ctx_a.downcast::<CtxObjC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

async fn flow_await_output_string_any_downcast_leaf(n: String) -> String {
    let _a = p("fixture.rs:280:10 flow_await_output_string_any_downcast_leaf");
    n
}

// Pending once (flow_await_output_string_any_downcast_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_any_downcast_held(n: String) -> String {
    let _a = p("fixture.rs:286:10 flow_await_output_string_any_downcast_held");
    let _y = flow_await_output_string_any_downcast_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:292:4 flow_await_output_string_any_downcast_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_any_downcast_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_any_downcast_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:310:8 flow_await_output_string_any_downcast_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

type CtxFnse = Box<dyn Fn(String)>;

pub fn flow_await_output_string_any_downcast() {
    let _a = p("fixture.rs:322:8 flow_await_output_string_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnse = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:325:35 closure");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let unused = flow_await_output_string_any_downcast_leaf(u);
        let fut = async move {
            let one = flow_await_output_string_any_downcast_leaf(a).await;
            let two = flow_await_output_string_any_downcast_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_string_any_downcast_block_on(fut);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnse>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

async fn flow_await_output_string_any_method_leaf(n: String) -> String {
    let _a = p("fixture.rs:346:10 flow_await_output_string_any_method_leaf");
    n
}

// Pending once (flow_await_output_string_any_method_Yield, from the template), so the value b is held in the future's state across the await point.
async fn flow_await_output_string_any_method_held(n: String) -> String {
    let _a = p("fixture.rs:352:10 flow_await_output_string_any_method_held");
    let _y = flow_await_output_string_any_method_Yield { ready: false }.await;
    n
}

fn flow_await_output_string_any_method_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:358:4 flow_await_output_string_any_method_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct flow_await_output_string_any_method_Yield {
    ready: bool,
}

impl std::future::Future for flow_await_output_string_any_method_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:376:8 flow_await_output_string_any_method_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

struct CtxObjSE;

impl CtxObjSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:389:8 CtxObjSE::run");
        let a: String = ctx_src;
        let b: String = "c20".to_string();
        let u: String = "c30".to_string();
        let unused = flow_await_output_string_any_method_leaf(u);
        let fut = async move {
            let one = flow_await_output_string_any_method_leaf(a).await;
            let two = flow_await_output_string_any_method_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = flow_await_output_string_any_method_block_on(fut);
        sink_string(r);
    }
}

pub fn flow_await_output_string_any_method() {
    let _a = p("fixture.rs:405:8 flow_await_output_string_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSE);
    let ctx_d = ctx_a.downcast::<CtxObjSE>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}

async fn ctrl_2_any_downcast_leaf(n: String) -> String {
    let _a = p("fixture.rs:414:10 ctrl_2_any_downcast_leaf");
    n
}

// Pending once (ctrl_2_any_downcast_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_any_downcast_held(n: String) -> String {
    let _a = p("fixture.rs:420:10 ctrl_2_any_downcast_held");
    let _y = ctrl_2_any_downcast_Yield { ready: false }.await;
    n
}

fn ctrl_2_any_downcast_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:426:4 ctrl_2_any_downcast_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_any_downcast_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_any_downcast_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:444:8 ctrl_2_any_downcast_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

type CtxFnsc = Box<dyn Fn(String)>;

pub fn ctrl_2_any_downcast() {
    let _a = p("fixture.rs:456:8 ctrl_2_any_downcast");
    let ctx_s = source_string();
    let ctx_b: CtxFnsc = Box::new(|ctx_src: String| {
        let _a = p("fixture.rs:459:35 closure");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let unused = ctrl_2_any_downcast_leaf(u);
        let fut = async move {
            let one = ctrl_2_any_downcast_leaf(a).await;
            let two = ctrl_2_any_downcast_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_2_any_downcast_block_on(fut);
        sink_string(r);
    });
    let ctx_a: Box<dyn std::any::Any> = Box::new(ctx_b);
    let ctx_d = ctx_a.downcast_ref::<CtxFnsc>();
    let ctx_f: &Box<dyn Fn(String)> =
        ctx_d.unwrap();
    ctx_f(ctx_s);
}

async fn ctrl_2_any_method_leaf(n: String) -> String {
    let _a = p("fixture.rs:480:10 ctrl_2_any_method_leaf");
    n
}

// Pending once (ctrl_2_any_method_Yield, from the template), so the value b is held in the future's state across the await point.
async fn ctrl_2_any_method_held(n: String) -> String {
    let _a = p("fixture.rs:486:10 ctrl_2_any_method_held");
    let _y = ctrl_2_any_method_Yield { ready: false }.await;
    n
}

fn ctrl_2_any_method_block_on<F: std::future::Future>(fut: F) -> F::Output {
    let _a = p("fixture.rs:492:4 ctrl_2_any_method_block_on");
    let mut pinned = Box::pin(fut);
    let mut cx = std::task::Context::from_waker(std::task::Waker::noop());
    loop {
        if let std::task::Poll::Ready(v) = std::future::Future::poll(pinned.as_mut(), &mut cx) {
            return v;
        }
    }
}

#[allow(non_camel_case_types)]
struct ctrl_2_any_method_Yield {
    ready: bool,
}

impl std::future::Future for ctrl_2_any_method_Yield {
    type Output = i32;
    fn poll(mut self: std::pin::Pin<&mut Self>, _cx: &mut std::task::Context<'_>) -> std::task::Poll<i32> {
        let _a = p("fixture.rs:510:8 ctrl_2_any_method_Yield_poll");
        if self.ready {
            return std::task::Poll::Ready(7);
        }
        self.ready = true;
        std::task::Poll::Pending
    }
}

struct CtxObjSC;

impl CtxObjSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:523:8 CtxObjSC::run");
        let a: String = "c10".to_string();
        let b: String = "c20".to_string();
        let u: String = ctx_src;
        let unused = ctrl_2_any_method_leaf(u);
        let fut = async move {
            let one = ctrl_2_any_method_leaf(a).await;
            let two = ctrl_2_any_method_held(b).await;
            if crate::rt::d() { one } else { two }
        };
        let r = ctrl_2_any_method_block_on(fut);
        sink_string(r);
    }
}

pub fn ctrl_2_any_method() {
    let _a = p("fixture.rs:539:8 ctrl_2_any_method");
    let ctx_s = source_string();
    let ctx_a: Box<dyn std::any::Any> = Box::new(CtxObjSC);
    let ctx_d = ctx_a.downcast::<CtxObjSC>();
    let ctx_o = ctx_d.unwrap();
    ctx_o.run(ctx_s);
}
