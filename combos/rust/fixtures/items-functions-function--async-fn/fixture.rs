use crate::rt::{p, t};

#[path = "carrier.rs"]
mod carrier_file;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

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

pub fn ctx_call_e(ctx_src: i64) {
    let _a = p("fixture.rs:31:8 ctx_call_e");
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_call_id(a);
    let r = flow_arg_call_run(fut);
    sink(r);
}

pub fn flow_arg_call() {
    let _a = p("fixture.rs:40:8 flow_arg_call");
    let ctx_s = source();
    ctx_call_e(ctx_s);
}

async fn flow_arg_generic_id(a: i64) -> i64 { a }

fn flow_arg_generic_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:48:4 flow_arg_generic_run");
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
    let _a = p("fixture.rs:62:8 flow_arg_generic");
    let ctx_s = source();
    ctx_gen_e(ctx_s);
}

pub fn ctx_gen_e<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:68:8 ctx_gen_e");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_generic_id(a);
    let r = flow_arg_generic_run(fut);
    sink(r);
}

pub fn flow_arg_file() {
    let _a = p("fixture.rs:78:8 flow_arg_file");
    let ctx_s = source();
    carrier_file::ctx_file_e(ctx_s);
}

pub fn flow_arg_pkg() {
    let _a = p("fixture.rs:84:8 flow_arg_pkg");
    let ctx_s = source();
    ext::ctx_pkg_e(ctx_s);
}

async fn flow_arg_closure_id(a: i64) -> i64 { a }

fn flow_arg_closure_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:92:4 flow_arg_closure_run");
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
    let _a = p("fixture.rs:106:8 flow_arg_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:109:18 closure");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let fut = flow_arg_closure_id(a);
        let r = flow_arg_closure_run(fut);
        sink(r);
    };
    ctx_cl();
}

async fn flow_arg_iface_id(a: i64) -> i64 { a }

fn flow_arg_iface_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:122:4 flow_arg_iface_run");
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
    fn run(&self, ctx_src: i64);
}

struct CtxImplE;

impl CtxRunnerE for CtxImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:143:8 CtxImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let fut = flow_arg_iface_id(a);
        let r = flow_arg_iface_run(fut);
        sink(r);
    }
}

pub fn flow_arg_iface() {
    let _a = p("fixture.rs:153:8 flow_arg_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerE = &CtxImplE;
    ctx_r.run(ctx_s);
}

async fn flow_arg_field_id(a: i64) -> i64 { a }

fn flow_arg_field_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:162:4 flow_arg_field_run");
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

pub fn flow_arg_field() {
    let _a = p("fixture.rs:180:8 flow_arg_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxE { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_field_id(a);
    let r = flow_arg_field_run(fut);
    sink(r);
}

async fn flow_arg_elem_id(a: i64) -> i64 { a }

fn flow_arg_elem_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:195:4 flow_arg_elem_run");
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

pub fn flow_arg_elem() {
    let _a = p("fixture.rs:209:8 flow_arg_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_elem_id(a);
    let r = flow_arg_elem_run(fut);
    sink(r);
}

async fn flow_arg_ref_id(a: i64) -> i64 { a }

fn flow_arg_ref_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:223:4 flow_arg_ref_run");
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

pub fn ctx_store_e(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:237:8 ctx_store_e");
    *ctx_p = ctx_v;
}

pub fn flow_arg_ref() {
    let _a = p("fixture.rs:242:8 flow_arg_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_e(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = ctx_src;
    let u: i64 = 20;
    let fut = flow_arg_ref_id(a);
    let r = flow_arg_ref_run(fut);
    sink(r);
}

async fn ctrl_1_call_id(a: i64) -> i64 { a }

fn ctrl_1_call_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:257:4 ctrl_1_call_run");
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

pub fn ctx_call_c(ctx_src: i64) {
    let _a = p("fixture.rs:271:8 ctx_call_c");
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_call_id(a);
    let r = ctrl_1_call_run(fut);
    sink(r);
}

pub fn ctrl_1_call() {
    let _a = p("fixture.rs:280:8 ctrl_1_call");
    let ctx_s = source();
    ctx_call_c(ctx_s);
}

async fn ctrl_1_generic_id(a: i64) -> i64 { a }

fn ctrl_1_generic_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:288:4 ctrl_1_generic_run");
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
    let _a = p("fixture.rs:302:8 ctrl_1_generic");
    let ctx_s = source();
    ctx_gen_c(ctx_s);
}

pub fn ctx_gen_c<CtxT: Into<i64>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:308:8 ctx_gen_c");
    let ctx_src: i64 = ctx_p.into();
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_generic_id(a);
    let r = ctrl_1_generic_run(fut);
    sink(r);
}

pub fn ctrl_1_file() {
    let _a = p("fixture.rs:318:8 ctrl_1_file");
    let ctx_s = source();
    carrier_file::ctx_file_c(ctx_s);
}

pub fn ctrl_1_pkg() {
    let _a = p("fixture.rs:324:8 ctrl_1_pkg");
    let ctx_s = source();
    ext::ctx_pkg_c(ctx_s);
}

async fn ctrl_1_closure_id(a: i64) -> i64 { a }

fn ctrl_1_closure_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:332:4 ctrl_1_closure_run");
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
    let _a = p("fixture.rs:346:8 ctrl_1_closure");
    let ctx_src = source();
    let ctx_cl = || {
        let _a = p("fixture.rs:349:18 closure");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let fut = ctrl_1_closure_id(a);
        let r = ctrl_1_closure_run(fut);
        sink(r);
    };
    ctx_cl();
}

async fn ctrl_1_iface_id(a: i64) -> i64 { a }

fn ctrl_1_iface_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:362:4 ctrl_1_iface_run");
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
    fn run(&self, ctx_src: i64);
}

struct CtxImplC;

impl CtxRunnerC for CtxImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:383:8 CtxImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let fut = ctrl_1_iface_id(a);
        let r = ctrl_1_iface_run(fut);
        sink(r);
    }
}

pub fn ctrl_1_iface() {
    let _a = p("fixture.rs:393:8 ctrl_1_iface");
    let ctx_s = source();
    let ctx_r: &dyn CtxRunnerC = &CtxImplC;
    ctx_r.run(ctx_s);
}

async fn ctrl_1_field_id(a: i64) -> i64 { a }

fn ctrl_1_field_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:402:4 ctrl_1_field_run");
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

pub fn ctrl_1_field() {
    let _a = p("fixture.rs:420:8 ctrl_1_field");
    let ctx_s = source();
    let mut ctx_b = CtxBoxC { f: 0 };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_field_id(a);
    let r = ctrl_1_field_run(fut);
    sink(r);
}

async fn ctrl_1_elem_id(a: i64) -> i64 { a }

fn ctrl_1_elem_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:435:4 ctrl_1_elem_run");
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

pub fn ctrl_1_elem() {
    let _a = p("fixture.rs:449:8 ctrl_1_elem");
    let ctx_s = source();
    let ctx_e = [ctx_s];
    let ctx_src = ctx_e[0];
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_elem_id(a);
    let r = ctrl_1_elem_run(fut);
    sink(r);
}

async fn ctrl_1_ref_id(a: i64) -> i64 { a }

fn ctrl_1_ref_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:463:4 ctrl_1_ref_run");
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

pub fn ctx_store_c(ctx_p: &mut i64, ctx_v: i64) {
    let _a = p("fixture.rs:477:8 ctx_store_c");
    *ctx_p = ctx_v;
}

pub fn ctrl_1_ref() {
    let _a = p("fixture.rs:482:8 ctrl_1_ref");
    let ctx_s = source();
    let mut ctx_slot: i64 = 0;
    ctx_store_c(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: i64 = 10;
    let u: i64 = ctx_src;
    let fut = ctrl_1_ref_id(a);
    let r = ctrl_1_ref_run(fut);
    sink(r);
}

async fn flow_arg_string_call_id(a: String) -> String { a }

fn flow_arg_string_call_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:497:4 flow_arg_string_call_run");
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

pub fn ctx_call_se(ctx_src: String) {
    let _a = p("fixture.rs:511:8 ctx_call_se");
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let fut = flow_arg_string_call_id(a);
    let r = flow_arg_string_call_run(fut);
    sink_string(r);
}

pub fn flow_arg_string_call() {
    let _a = p("fixture.rs:520:8 flow_arg_string_call");
    let ctx_s = source_string();
    ctx_call_se(ctx_s);
}

async fn flow_arg_string_generic_id(a: String) -> String { a }

fn flow_arg_string_generic_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:528:4 flow_arg_string_generic_run");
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

pub fn flow_arg_string_generic() {
    let _a = p("fixture.rs:542:8 flow_arg_string_generic");
    let ctx_s = source_string();
    ctx_gen_se(ctx_s);
}

pub fn ctx_gen_se<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:548:8 ctx_gen_se");
    let ctx_src: String = ctx_p.into();
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let fut = flow_arg_string_generic_id(a);
    let r = flow_arg_string_generic_run(fut);
    sink_string(r);
}

pub fn flow_arg_string_file() {
    let _a = p("fixture.rs:558:8 flow_arg_string_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_se(ctx_s);
}

pub fn flow_arg_string_pkg() {
    let _a = p("fixture.rs:564:8 flow_arg_string_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_se(ctx_s);
}

async fn flow_arg_string_closure_id(a: String) -> String { a }

fn flow_arg_string_closure_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:572:4 flow_arg_string_closure_run");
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

pub fn flow_arg_string_closure() {
    let _a = p("fixture.rs:586:8 flow_arg_string_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:589:18 closure");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let fut = flow_arg_string_closure_id(a);
        let r = flow_arg_string_closure_run(fut);
        sink_string(r);
    };
    ctx_cl();
}

async fn flow_arg_string_iface_id(a: String) -> String { a }

fn flow_arg_string_iface_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:602:4 flow_arg_string_iface_run");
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

trait CtxRunnerSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplSE;

impl CtxRunnerSE for CtxImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:623:8 CtxImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let fut = flow_arg_string_iface_id(a);
        let r = flow_arg_string_iface_run(fut);
        sink_string(r);
    }
}

pub fn flow_arg_string_iface() {
    let _a = p("fixture.rs:633:8 flow_arg_string_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSE = &CtxImplSE;
    ctx_r.run(ctx_s);
}

async fn flow_arg_string_field_id(a: String) -> String { a }

fn flow_arg_string_field_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:642:4 flow_arg_string_field_run");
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

struct CtxBoxSE {
    f: String,
}

pub fn flow_arg_string_field() {
    let _a = p("fixture.rs:660:8 flow_arg_string_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSE { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let fut = flow_arg_string_field_id(a);
    let r = flow_arg_string_field_run(fut);
    sink_string(r);
}

async fn flow_arg_string_elem_id(a: String) -> String { a }

fn flow_arg_string_elem_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:675:4 flow_arg_string_elem_run");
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

pub fn flow_arg_string_elem() {
    let _a = p("fixture.rs:689:8 flow_arg_string_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let fut = flow_arg_string_elem_id(a);
    let r = flow_arg_string_elem_run(fut);
    sink_string(r);
}

async fn flow_arg_string_ref_id(a: String) -> String { a }

fn flow_arg_string_ref_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:703:4 flow_arg_string_ref_run");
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

pub fn ctx_store_se(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:717:8 ctx_store_se");
    *ctx_p = ctx_v;
}

pub fn flow_arg_string_ref() {
    let _a = p("fixture.rs:722:8 flow_arg_string_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_se(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = ctx_src;
    let u: String = "c20".to_string();
    let fut = flow_arg_string_ref_id(a);
    let r = flow_arg_string_ref_run(fut);
    sink_string(r);
}

async fn ctrl_2_call_id(a: String) -> String { a }

fn ctrl_2_call_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:737:4 ctrl_2_call_run");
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

pub fn ctx_call_sc(ctx_src: String) {
    let _a = p("fixture.rs:751:8 ctx_call_sc");
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let fut = ctrl_2_call_id(a);
    let r = ctrl_2_call_run(fut);
    sink_string(r);
}

pub fn ctrl_2_call() {
    let _a = p("fixture.rs:760:8 ctrl_2_call");
    let ctx_s = source_string();
    ctx_call_sc(ctx_s);
}

async fn ctrl_2_generic_id(a: String) -> String { a }

fn ctrl_2_generic_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:768:4 ctrl_2_generic_run");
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

pub fn ctrl_2_generic() {
    let _a = p("fixture.rs:782:8 ctrl_2_generic");
    let ctx_s = source_string();
    ctx_gen_sc(ctx_s);
}

pub fn ctx_gen_sc<CtxT: Into<String>>(ctx_p: CtxT) {
    let _a = p("fixture.rs:788:8 ctx_gen_sc");
    let ctx_src: String = ctx_p.into();
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let fut = ctrl_2_generic_id(a);
    let r = ctrl_2_generic_run(fut);
    sink_string(r);
}

pub fn ctrl_2_file() {
    let _a = p("fixture.rs:798:8 ctrl_2_file");
    let ctx_s = source_string();
    carrier_file::ctx_file_sc(ctx_s);
}

pub fn ctrl_2_pkg() {
    let _a = p("fixture.rs:804:8 ctrl_2_pkg");
    let ctx_s = source_string();
    ext::ctx_pkg_sc(ctx_s);
}

async fn ctrl_2_closure_id(a: String) -> String { a }

fn ctrl_2_closure_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:812:4 ctrl_2_closure_run");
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

pub fn ctrl_2_closure() {
    let _a = p("fixture.rs:826:8 ctrl_2_closure");
    let ctx_src = source_string();
    let ctx_cl = || {
        let _a = p("fixture.rs:829:18 closure");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let fut = ctrl_2_closure_id(a);
        let r = ctrl_2_closure_run(fut);
        sink_string(r);
    };
    ctx_cl();
}

async fn ctrl_2_iface_id(a: String) -> String { a }

fn ctrl_2_iface_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:842:4 ctrl_2_iface_run");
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

trait CtxRunnerSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplSC;

impl CtxRunnerSC for CtxImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:863:8 CtxImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let fut = ctrl_2_iface_id(a);
        let r = ctrl_2_iface_run(fut);
        sink_string(r);
    }
}

pub fn ctrl_2_iface() {
    let _a = p("fixture.rs:873:8 ctrl_2_iface");
    let ctx_s = source_string();
    let ctx_r: &dyn CtxRunnerSC = &CtxImplSC;
    ctx_r.run(ctx_s);
}

async fn ctrl_2_field_id(a: String) -> String { a }

fn ctrl_2_field_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:882:4 ctrl_2_field_run");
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

struct CtxBoxSC {
    f: String,
}

pub fn ctrl_2_field() {
    let _a = p("fixture.rs:900:8 ctrl_2_field");
    let ctx_s = source_string();
    let mut ctx_b = CtxBoxSC { f: String::new() };
    ctx_b.f = ctx_s;
    let ctx_src = ctx_b.f;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let fut = ctrl_2_field_id(a);
    let r = ctrl_2_field_run(fut);
    sink_string(r);
}

async fn ctrl_2_elem_id(a: String) -> String { a }

fn ctrl_2_elem_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:915:4 ctrl_2_elem_run");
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

pub fn ctrl_2_elem() {
    let _a = p("fixture.rs:929:8 ctrl_2_elem");
    let ctx_s = source_string();
    let ctx_e = [ctx_s];
    let [ctx_src] = ctx_e;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let fut = ctrl_2_elem_id(a);
    let r = ctrl_2_elem_run(fut);
    sink_string(r);
}

async fn ctrl_2_ref_id(a: String) -> String { a }

fn ctrl_2_ref_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:943:4 ctrl_2_ref_run");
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

pub fn ctx_store_sc(ctx_p: &mut String, ctx_v: String) {
    let _a = p("fixture.rs:957:8 ctx_store_sc");
    *ctx_p = ctx_v;
}

pub fn ctrl_2_ref() {
    let _a = p("fixture.rs:962:8 ctrl_2_ref");
    let ctx_s = source_string();
    let mut ctx_slot: String = String::new();
    ctx_store_sc(&mut ctx_slot, ctx_s);
    let ctx_src = ctx_slot;
    let a: String = "c10".to_string();
    let u: String = ctx_src;
    let fut = ctrl_2_ref_id(a);
    let r = ctrl_2_ref_run(fut);
    sink_string(r);
}
