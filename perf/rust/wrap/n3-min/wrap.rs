use std::sync::atomic::{AtomicUsize, Ordering};

static CALLS: AtomicUsize = AtomicUsize::new(0);

pub type Handler = Box<dyn Fn(i64)>;

pub fn wrap0(next: Handler) -> Handler {
    Box::new(move |r: i64| {
        CALLS.fetch_add(1, Ordering::Relaxed);
        next(r);
    })
}

pub fn drop(next: Handler) -> Handler {
    Box::new(move |_: i64| {
        next(0);
    })
}

pub fn build0(h: Handler) -> Handler { wrap0(h) }

pub fn cbuild0(h: Handler) -> Handler { drop(h) }

pub type s_Handler = Box<dyn Fn(String)>;

pub fn s_wrap0(next: s_Handler) -> s_Handler {
    Box::new(move |r: String| {
        CALLS.fetch_add(1, Ordering::Relaxed);
        next(r);
    })
}

pub fn s_drop(next: s_Handler) -> s_Handler {
    Box::new(move |_: String| {
        next(String::new());
    })
}

pub fn s_build0(h: s_Handler) -> s_Handler { s_wrap0(h) }

pub fn s_cbuild0(h: s_Handler) -> s_Handler { s_drop(h) }
