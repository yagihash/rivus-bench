use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

async fn flow_arg_call_id(a: i64) -> i64 { a }

fn flow_arg_call_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:17:4 flow_arg_call_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

pub fn ctx_call_e(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:31:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_call_id(a);
    let r = flow_arg_call_run(fut);
    r
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:40:8 flow_arg_call");
    let ctx_s = source();
    let ctx_r = ctx_call_e(ctx_s);
    sink(ctx_r);
}

async fn flow_arg_generic_id(a: i64) -> i64 { a }

fn flow_arg_generic_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:49:4 flow_arg_generic_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

pub fn flow_arg_generic() {
    let _a = p("fixture.rs:63:8 flow_arg_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_e(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:70:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_generic_id(a);
    let r = flow_arg_generic_run(fut);
    r
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:80:8 flow_arg_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_e(ctx_s);
    sink(ctx_r);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:87:8 flow_arg_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_e(ctx_s);
    sink(ctx_r);
}

async fn flow_arg_closure_id(a: i64) -> i64 { a }

fn flow_arg_closure_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:96:4 flow_arg_closure_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

pub fn flow_arg_closure() {
    let _a = p("fixture.rs:110:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:113:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let fut = flow_arg_closure_id(a);
        let r = flow_arg_closure_run(fut);
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

async fn flow_arg_iface_id(a: i64) -> i64 { a }

fn flow_arg_iface_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:127:4 flow_arg_iface_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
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
        let _a = p("fixture.rs:148:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let fut = flow_arg_iface_id(a);
        let r = flow_arg_iface_run(fut);
        r
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:158:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

async fn flow_arg_field_id(a: i64) -> i64 { a }

fn flow_arg_field_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:168:4 flow_arg_field_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

struct CtxBoxE {
    f: i64,
}

impl CtxBoxE {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:187:8 CtxBoxE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let fut = flow_arg_field_id(a);
        let r = flow_arg_field_run(fut);
        self.f = r;
    }
}

pub fn flow_arg_field() {
    let _a = p("fixture.rs:197:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

async fn flow_arg_elem_id(a: i64) -> i64 { a }

fn flow_arg_elem_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:208:4 flow_arg_elem_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

pub fn ctx_elem_e(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:222:8 ctx_elem_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_elem_id(a);
    let r = flow_arg_elem_run(fut);
    [r]
}

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:231:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_e(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

async fn flow_arg_ref_id(a: i64) -> i64 { a }

fn flow_arg_ref_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:241:4 flow_arg_ref_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

pub fn ctx_out_e(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:255:8 ctx_out_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_ref_id(a);
    let r = flow_arg_ref_run(fut);
    *ctx_o = r;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:264:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_e(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}

async fn ctrl_1_call_id(a: i64) -> i64 { a }

fn ctrl_1_call_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:275:4 ctrl_1_call_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

pub fn ctx_call_c(ctx_src: i64) -> i64 {
    let _a = p("fixture.rs:289:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_call_id(a);
    let r = ctrl_1_call_run(fut);
    r
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:298:8 ctrl_1_call");
    let ctx_s = source();
    let ctx_r = ctx_call_c(ctx_s);
    sink(ctx_r);
}

async fn ctrl_1_generic_id(a: i64) -> i64 { a }

fn ctrl_1_generic_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:307:4 ctrl_1_generic_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

pub fn ctrl_1_generic() {
    let _a = p("fixture.rs:321:8 ctrl_1_generic");
    let ctx_s = source();
    let ctx_r = ctx_gen_c(ctx_s);
    sink(ctx_r);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) -> i64 {
    let _a = p("fixture.rs:328:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_generic_id(a);
    let r = ctrl_1_generic_run(fut);
    r
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:338:8 ctrl_1_file");
    let ctx_s = source();
    let ctx_r = carrier_file::ctx_file_c(ctx_s);
    sink(ctx_r);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:345:8 ctrl_1_pkg");
    let ctx_s = source();
    let ctx_r = ext::ctx_pkg_c(ctx_s);
    sink(ctx_r);
}

async fn ctrl_1_closure_id(a: i64) -> i64 { a }

fn ctrl_1_closure_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:354:4 ctrl_1_closure_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

pub fn ctrl_1_closure() {
    let _a = p("fixture.rs:368:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || -> i64 {
        let _a = p("fixture.rs:371:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let fut = ctrl_1_closure_id(a);
        let r = ctrl_1_closure_run(fut);
        r
    };
    let ctx_r = ctx_cl();
    sink(ctx_r);
}

async fn ctrl_1_iface_id(a: i64) -> i64 { a }

fn ctrl_1_iface_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:385:4 ctrl_1_iface_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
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
        let _a = p("fixture.rs:406:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let fut = ctrl_1_iface_id(a);
        let r = ctrl_1_iface_run(fut);
        r
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:416:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    let ctx_v = ctx_r.run(ctx_s);
    sink(ctx_v);
}

async fn ctrl_1_field_id(a: i64) -> i64 { a }

fn ctrl_1_field_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:426:4 ctrl_1_field_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

struct CtxBoxC {
    f: i64,
}

impl CtxBoxC {
    fn run(&mut self, ctx_src: i64) {
        let _a = p("fixture.rs:445:8 CtxBoxC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let fut = ctrl_1_field_id(a);
        let r = ctrl_1_field_run(fut);
        self.f = r;
    }
}

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:455:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.run(ctx_s);
    let ctx_r = ctx_b.f;
    sink(ctx_r);
}

async fn ctrl_1_elem_id(a: i64) -> i64 { a }

fn ctrl_1_elem_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:466:4 ctrl_1_elem_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

pub fn ctx_elem_c(ctx_src: i64) -> [i64; 1] {
    let _a = p("fixture.rs:480:8 ctx_elem_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_elem_id(a);
    let r = ctrl_1_elem_run(fut);
    [r]
}

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:489:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = ctx_elem_c(ctx_s);
    let ctx_r = ctx_e[0];
    sink(ctx_r);
}

async fn ctrl_1_ref_id(a: i64) -> i64 { a }

fn ctrl_1_ref_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:499:4 ctrl_1_ref_run");
    let mut f = Box::pin(f);
    let waker = std::task::Waker::noop();
    let mut cx = std::task::Context::from_waker(waker);
    loop {
        let pinned = f.as_mut();
        let step = pinned.poll(&mut cx);
        if let std::task::Poll::Ready(v) = step {
            return v;
        }
    }
}

pub fn ctx_out_c(ctx_src: i64, ctx_o: &mut i64) {
    let _a = p("fixture.rs:513:8 ctx_out_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_ref_id(a);
    let r = ctrl_1_ref_run(fut);
    *ctx_o = r;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:522:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_out_c(ctx_s, &mut ctx_slot);
    let ctx_r = ctx_slot;
    sink(ctx_r);
}
