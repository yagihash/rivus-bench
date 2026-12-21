use std::sync::atomic::{AtomicUsize, Ordering};
use crate::wide::*;

static CALLS: AtomicUsize = AtomicUsize::new(0);

pub type Handler = Box<dyn Fn(W0)>;

pub fn wrap0(next: Handler) -> Handler {
    Box::new(move |r: W0| {
        CALLS.fetch_add(1, Ordering::Relaxed);
        next(r);
    })
}

pub fn wrap1(next: Handler) -> Handler {
    Box::new(move |r: W0| {
        CALLS.fetch_add(1, Ordering::Relaxed);
        next(r);
    })
}

pub fn wrap2(next: Handler) -> Handler {
    Box::new(move |r: W0| {
        CALLS.fetch_add(1, Ordering::Relaxed);
        next(r);
    })
}

pub fn wrap3(next: Handler) -> Handler {
    Box::new(move |r: W0| {
        CALLS.fetch_add(1, Ordering::Relaxed);
        next(r);
    })
}

pub fn drop(next: Handler) -> Handler {
    Box::new(move |_: W0| {
        next(new_wide());
    })
}

pub fn build0(h: Handler) -> Handler { wrap0(build1(h)) }

pub fn build1(h: Handler) -> Handler { wrap1(build2(h)) }

pub fn build2(h: Handler) -> Handler { wrap2(build3(h)) }

pub fn build3(h: Handler) -> Handler { wrap3(h) }

pub fn cbuild0(h: Handler) -> Handler { wrap0(cbuild1(h)) }

pub fn cbuild1(h: Handler) -> Handler { wrap1(cbuild2(h)) }

pub fn cbuild2(h: Handler) -> Handler { drop(cbuild3(h)) }

pub fn cbuild3(h: Handler) -> Handler { wrap3(h) }

pub type s_Handler = Box<dyn Fn(s_W0)>;

pub fn s_wrap0(next: s_Handler) -> s_Handler {
    Box::new(move |r: s_W0| {
        CALLS.fetch_add(1, Ordering::Relaxed);
        next(r);
    })
}

pub fn s_wrap1(next: s_Handler) -> s_Handler {
    Box::new(move |r: s_W0| {
        CALLS.fetch_add(1, Ordering::Relaxed);
        next(r);
    })
}

pub fn s_wrap2(next: s_Handler) -> s_Handler {
    Box::new(move |r: s_W0| {
        CALLS.fetch_add(1, Ordering::Relaxed);
        next(r);
    })
}

pub fn s_wrap3(next: s_Handler) -> s_Handler {
    Box::new(move |r: s_W0| {
        CALLS.fetch_add(1, Ordering::Relaxed);
        next(r);
    })
}

pub fn s_drop(next: s_Handler) -> s_Handler {
    Box::new(move |_: s_W0| {
        next(s_new_wide());
    })
}

pub fn s_build0(h: s_Handler) -> s_Handler { s_wrap0(s_build1(h)) }

pub fn s_build1(h: s_Handler) -> s_Handler { s_wrap1(s_build2(h)) }

pub fn s_build2(h: s_Handler) -> s_Handler { s_wrap2(s_build3(h)) }

pub fn s_build3(h: s_Handler) -> s_Handler { s_wrap3(h) }

pub fn s_cbuild0(h: s_Handler) -> s_Handler { s_wrap0(s_cbuild1(h)) }

pub fn s_cbuild1(h: s_Handler) -> s_Handler { s_wrap1(s_cbuild2(h)) }

pub fn s_cbuild2(h: s_Handler) -> s_Handler { s_drop(s_cbuild3(h)) }

pub fn s_cbuild3(h: s_Handler) -> s_Handler { s_wrap3(h) }
