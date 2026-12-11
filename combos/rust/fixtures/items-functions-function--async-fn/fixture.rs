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

async fn flow_arg_bound_id(a: i64) -> i64 { a }

fn flow_arg_bound_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:977:4 flow_arg_bound_run");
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

pub fn flow_arg_bound() {
    let _a = p("fixture.rs:991:8 flow_arg_bound");
    let ctx_s = source();
    ctx_bound_e(&CtxBoundImplE, ctx_s);
}

fn ctx_bound_e<CtxT: CtxBoundE>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:997:4 ctx_bound_e");
    ctx_r.run(ctx_p);
}

trait CtxBoundE {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplE;

impl CtxBoundE for CtxBoundImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1009:8 CtxBoundImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let fut = flow_arg_bound_id(a);
        let r = flow_arg_bound_run(fut);
        sink(r);
    }
}

async fn flow_arg_impl_arg_id(a: i64) -> i64 { a }

fn flow_arg_impl_arg_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1021:4 flow_arg_impl_arg_run");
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

pub fn flow_arg_impl_arg() {
    let _a = p("fixture.rs:1035:8 flow_arg_impl_arg");
    let ctx_s = source();
    ctx_implarg_e(&CtxImplArgImplE, ctx_s);
}

fn ctx_implarg_e(ctx_r: &impl CtxImplArgE, ctx_p: i64) {
    let _a = p("fixture.rs:1041:4 ctx_implarg_e");
    ctx_r.run(ctx_p);
}

trait CtxImplArgE {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplE;

impl CtxImplArgE for CtxImplArgImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1053:8 CtxImplArgImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let fut = flow_arg_impl_arg_id(a);
        let r = flow_arg_impl_arg_run(fut);
        sink(r);
    }
}

async fn flow_arg_impl_ret_id(a: i64) -> i64 { a }

fn flow_arg_impl_ret_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1065:4 flow_arg_impl_ret_run");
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

pub fn flow_arg_impl_ret() {
    let _a = p("fixture.rs:1079:8 flow_arg_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_e();
    ctx_r.run(ctx_s);
}

fn ctx_make_e() -> impl CtxMakeE {
    let _a = p("fixture.rs:1086:4 ctx_make_e");
    CtxMakeImplE
}

trait CtxMakeE {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplE;

impl CtxMakeE for CtxMakeImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1098:8 CtxMakeImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let fut = flow_arg_impl_ret_id(a);
        let r = flow_arg_impl_ret_run(fut);
        sink(r);
    }
}

async fn flow_arg_bound_dyn_id(a: i64) -> i64 { a }

fn flow_arg_bound_dyn_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1110:4 flow_arg_bound_dyn_run");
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

pub fn flow_arg_bound_dyn() {
    let _a = p("fixture.rs:1124:8 flow_arg_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_e(&CtxDynImplE, ctx_s);
}

fn ctx_dynarg_e(ctx_r: &dyn CtxDynE, ctx_p: i64) {
    let _a = p("fixture.rs:1130:4 ctx_dynarg_e");
    ctx_r.run(ctx_p);
}

trait CtxDynE {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplE;

impl CtxDynE for CtxDynImplE {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1142:8 CtxDynImplE::run");
        let a: i64 = ctx_src;
        let u: i64 = 20;
        let fut = flow_arg_bound_dyn_id(a);
        let r = flow_arg_bound_dyn_run(fut);
        sink(r);
    }
}

async fn ctrl_1_bound_id(a: i64) -> i64 { a }

fn ctrl_1_bound_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1154:4 ctrl_1_bound_run");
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

pub fn ctrl_1_bound() {
    let _a = p("fixture.rs:1168:8 ctrl_1_bound");
    let ctx_s = source();
    ctx_bound_c(&CtxBoundImplC, ctx_s);
}

fn ctx_bound_c<CtxT: CtxBoundC>(ctx_r: &CtxT, ctx_p: i64) {
    let _a = p("fixture.rs:1174:4 ctx_bound_c");
    ctx_r.run(ctx_p);
}

trait CtxBoundC {
    fn run(&self, ctx_src: i64);
}

struct CtxBoundImplC;

impl CtxBoundC for CtxBoundImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1186:8 CtxBoundImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let fut = ctrl_1_bound_id(a);
        let r = ctrl_1_bound_run(fut);
        sink(r);
    }
}

async fn ctrl_1_impl_arg_id(a: i64) -> i64 { a }

fn ctrl_1_impl_arg_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1198:4 ctrl_1_impl_arg_run");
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

pub fn ctrl_1_impl_arg() {
    let _a = p("fixture.rs:1212:8 ctrl_1_impl_arg");
    let ctx_s = source();
    ctx_implarg_c(&CtxImplArgImplC, ctx_s);
}

fn ctx_implarg_c(ctx_r: &impl CtxImplArgC, ctx_p: i64) {
    let _a = p("fixture.rs:1218:4 ctx_implarg_c");
    ctx_r.run(ctx_p);
}

trait CtxImplArgC {
    fn run(&self, ctx_src: i64);
}

struct CtxImplArgImplC;

impl CtxImplArgC for CtxImplArgImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1230:8 CtxImplArgImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let fut = ctrl_1_impl_arg_id(a);
        let r = ctrl_1_impl_arg_run(fut);
        sink(r);
    }
}

async fn ctrl_1_impl_ret_id(a: i64) -> i64 { a }

fn ctrl_1_impl_ret_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1242:4 ctrl_1_impl_ret_run");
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

pub fn ctrl_1_impl_ret() {
    let _a = p("fixture.rs:1256:8 ctrl_1_impl_ret");
    let ctx_s = source();
    let ctx_r = ctx_make_c();
    ctx_r.run(ctx_s);
}

fn ctx_make_c() -> impl CtxMakeC {
    let _a = p("fixture.rs:1263:4 ctx_make_c");
    CtxMakeImplC
}

trait CtxMakeC {
    fn run(&self, ctx_src: i64);
}

struct CtxMakeImplC;

impl CtxMakeC for CtxMakeImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1275:8 CtxMakeImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let fut = ctrl_1_impl_ret_id(a);
        let r = ctrl_1_impl_ret_run(fut);
        sink(r);
    }
}

async fn ctrl_1_bound_dyn_id(a: i64) -> i64 { a }

fn ctrl_1_bound_dyn_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1287:4 ctrl_1_bound_dyn_run");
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

pub fn ctrl_1_bound_dyn() {
    let _a = p("fixture.rs:1301:8 ctrl_1_bound_dyn");
    let ctx_s = source();
    ctx_dynarg_c(&CtxDynImplC, ctx_s);
}

fn ctx_dynarg_c(ctx_r: &dyn CtxDynC, ctx_p: i64) {
    let _a = p("fixture.rs:1307:4 ctx_dynarg_c");
    ctx_r.run(ctx_p);
}

trait CtxDynC {
    fn run(&self, ctx_src: i64);
}

struct CtxDynImplC;

impl CtxDynC for CtxDynImplC {
    fn run(&self, ctx_src: i64) {
        let _a = p("fixture.rs:1319:8 CtxDynImplC::run");
        let a: i64 = 10;
        let u: i64 = ctx_src;
        let fut = ctrl_1_bound_dyn_id(a);
        let r = ctrl_1_bound_dyn_run(fut);
        sink(r);
    }
}

async fn flow_arg_string_bound_id(a: String) -> String { a }

fn flow_arg_string_bound_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1331:4 flow_arg_string_bound_run");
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

pub fn flow_arg_string_bound() {
    let _a = p("fixture.rs:1345:8 flow_arg_string_bound");
    let ctx_s = source_string();
    ctx_bound_se(&CtxBoundImplSE, ctx_s);
}

fn ctx_bound_se<CtxT: CtxBoundSE>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1351:4 ctx_bound_se");
    ctx_r.run(ctx_p);
}

trait CtxBoundSE {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSE;

impl CtxBoundSE for CtxBoundImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1363:8 CtxBoundImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let fut = flow_arg_string_bound_id(a);
        let r = flow_arg_string_bound_run(fut);
        sink_string(r);
    }
}

async fn flow_arg_string_impl_arg_id(a: String) -> String { a }

fn flow_arg_string_impl_arg_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1375:4 flow_arg_string_impl_arg_run");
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

pub fn flow_arg_string_impl_arg() {
    let _a = p("fixture.rs:1389:8 flow_arg_string_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_se(&CtxImplArgImplSE, ctx_s);
}

fn ctx_implarg_se(ctx_r: &impl CtxImplArgSE, ctx_p: String) {
    let _a = p("fixture.rs:1395:4 ctx_implarg_se");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSE {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSE;

impl CtxImplArgSE for CtxImplArgImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1407:8 CtxImplArgImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let fut = flow_arg_string_impl_arg_id(a);
        let r = flow_arg_string_impl_arg_run(fut);
        sink_string(r);
    }
}

async fn flow_arg_string_impl_ret_id(a: String) -> String { a }

fn flow_arg_string_impl_ret_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1419:4 flow_arg_string_impl_ret_run");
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

pub fn flow_arg_string_impl_ret() {
    let _a = p("fixture.rs:1433:8 flow_arg_string_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_se();
    ctx_r.run(ctx_s);
}

fn ctx_make_se() -> impl CtxMakeSE {
    let _a = p("fixture.rs:1440:4 ctx_make_se");
    CtxMakeImplSE
}

trait CtxMakeSE {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSE;

impl CtxMakeSE for CtxMakeImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1452:8 CtxMakeImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let fut = flow_arg_string_impl_ret_id(a);
        let r = flow_arg_string_impl_ret_run(fut);
        sink_string(r);
    }
}

async fn flow_arg_string_bound_dyn_id(a: String) -> String { a }

fn flow_arg_string_bound_dyn_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1464:4 flow_arg_string_bound_dyn_run");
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

pub fn flow_arg_string_bound_dyn() {
    let _a = p("fixture.rs:1478:8 flow_arg_string_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_se(&CtxDynImplSE, ctx_s);
}

fn ctx_dynarg_se(ctx_r: &dyn CtxDynSE, ctx_p: String) {
    let _a = p("fixture.rs:1484:4 ctx_dynarg_se");
    ctx_r.run(ctx_p);
}

trait CtxDynSE {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSE;

impl CtxDynSE for CtxDynImplSE {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1496:8 CtxDynImplSE::run");
        let a: String = ctx_src;
        let u: String = "c20".to_string();
        let fut = flow_arg_string_bound_dyn_id(a);
        let r = flow_arg_string_bound_dyn_run(fut);
        sink_string(r);
    }
}

async fn ctrl_2_bound_id(a: String) -> String { a }

fn ctrl_2_bound_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1508:4 ctrl_2_bound_run");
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

pub fn ctrl_2_bound() {
    let _a = p("fixture.rs:1522:8 ctrl_2_bound");
    let ctx_s = source_string();
    ctx_bound_sc(&CtxBoundImplSC, ctx_s);
}

fn ctx_bound_sc<CtxT: CtxBoundSC>(ctx_r: &CtxT, ctx_p: String) {
    let _a = p("fixture.rs:1528:4 ctx_bound_sc");
    ctx_r.run(ctx_p);
}

trait CtxBoundSC {
    fn run(&self, ctx_src: String);
}

struct CtxBoundImplSC;

impl CtxBoundSC for CtxBoundImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1540:8 CtxBoundImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let fut = ctrl_2_bound_id(a);
        let r = ctrl_2_bound_run(fut);
        sink_string(r);
    }
}

async fn ctrl_2_impl_arg_id(a: String) -> String { a }

fn ctrl_2_impl_arg_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1552:4 ctrl_2_impl_arg_run");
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

pub fn ctrl_2_impl_arg() {
    let _a = p("fixture.rs:1566:8 ctrl_2_impl_arg");
    let ctx_s = source_string();
    ctx_implarg_sc(&CtxImplArgImplSC, ctx_s);
}

fn ctx_implarg_sc(ctx_r: &impl CtxImplArgSC, ctx_p: String) {
    let _a = p("fixture.rs:1572:4 ctx_implarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxImplArgSC {
    fn run(&self, ctx_src: String);
}

struct CtxImplArgImplSC;

impl CtxImplArgSC for CtxImplArgImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1584:8 CtxImplArgImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let fut = ctrl_2_impl_arg_id(a);
        let r = ctrl_2_impl_arg_run(fut);
        sink_string(r);
    }
}

async fn ctrl_2_impl_ret_id(a: String) -> String { a }

fn ctrl_2_impl_ret_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1596:4 ctrl_2_impl_ret_run");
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

pub fn ctrl_2_impl_ret() {
    let _a = p("fixture.rs:1610:8 ctrl_2_impl_ret");
    let ctx_s = source_string();
    let ctx_r = ctx_make_sc();
    ctx_r.run(ctx_s);
}

fn ctx_make_sc() -> impl CtxMakeSC {
    let _a = p("fixture.rs:1617:4 ctx_make_sc");
    CtxMakeImplSC
}

trait CtxMakeSC {
    fn run(&self, ctx_src: String);
}

struct CtxMakeImplSC;

impl CtxMakeSC for CtxMakeImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1629:8 CtxMakeImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let fut = ctrl_2_impl_ret_id(a);
        let r = ctrl_2_impl_ret_run(fut);
        sink_string(r);
    }
}

async fn ctrl_2_bound_dyn_id(a: String) -> String { a }

fn ctrl_2_bound_dyn_run<F: std::future::Future>(f: F) -> F::Output {
    let _a = p("fixture.rs:1641:4 ctrl_2_bound_dyn_run");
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

pub fn ctrl_2_bound_dyn() {
    let _a = p("fixture.rs:1655:8 ctrl_2_bound_dyn");
    let ctx_s = source_string();
    ctx_dynarg_sc(&CtxDynImplSC, ctx_s);
}

fn ctx_dynarg_sc(ctx_r: &dyn CtxDynSC, ctx_p: String) {
    let _a = p("fixture.rs:1661:4 ctx_dynarg_sc");
    ctx_r.run(ctx_p);
}

trait CtxDynSC {
    fn run(&self, ctx_src: String);
}

struct CtxDynImplSC;

impl CtxDynSC for CtxDynImplSC {
    fn run(&self, ctx_src: String) {
        let _a = p("fixture.rs:1673:8 CtxDynImplSC::run");
        let a: String = "c10".to_string();
        let u: String = ctx_src;
        let fut = ctrl_2_bound_dyn_id(a);
        let r = ctrl_2_bound_dyn_run(fut);
        sink_string(r);
    }
}
