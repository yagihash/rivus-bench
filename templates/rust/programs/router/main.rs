// A router with a middleware chain: the request goes down through next, the response comes back up through the return values,
// and a per-request bag carries values between the layers.
use crate::effects::Effects;
use crate::mw::{auth_mw, chain, handle, limit_mw, log_mw, pick_run, recover_mw, routes};
use crate::types::{Hold, Named, Req, Shared};
use std::cell::RefCell;
use std::rc::Rc;

/// serve builds the router and the chain, handles one request and writes the response.
fn serve(ok: bool, used: i64, path: &str) {
    {{probe}}
    let e: Shared = Rc::new(RefCell::new(Effects::new()));
    let h = chain(routes().handler(), vec![recover_mw(&e), log_mw(&e), auth_mw(ok, &e), limit_mw(used, 100)]);
    let req = Req {
        path: path.to_string(),
        header: {{source "s-hdr"}}source_string_at("s-hdr"),
        body: {{source "s-body"}}source_string_at("s-body"),
        token: {{source "s-tok"}}source_string_at("s-tok"),
    };
    let resp = handle(&h, &req);
    e.borrow_mut().{{layer "write"}}respond(&resp);
}

/// rt_ok is a user request that passes the auth; its handler may fail.
pub fn rt_ok() {
    {{probe}}
    serve(true, 0, &format!("/users/{}", {{source "s-id"}}source_string_at("s-id")));
}

/// rt_deny is a user request that the auth refuses.
pub fn rt_deny() {
    {{probe}}
    serve(false, 0, "/users/7");
}

/// rt_limit is a health request of a client whose quota is the source; its handler overwrites the user.
pub fn rt_limit() {
    {{probe}}
    serve(true, {{source "s-n"}}source_at("s-n"), "/health");
}

/// rt_table builds a table of two handlers that each write a captured value, and calls the one named "hot" through the middleware closure.
pub fn rt_table() {
    {{probe}}
    let hot = {{source "s-hot"}}source_string_at("s-hot");
    let cold = {{source "s-cold"}}source_string_at("s-cold");
    let tab = vec![
        {{layer "tput"}}Named {
            name: "hot",
            run: {{layer "tcap"}}Box::new(move |h: &mut Hold| {
                {{probe}}
                {{layer "tout"}}h.out = hot.clone();
            }),
        },
        Named {
            name: "cold",
            run: Box::new(move |h: &mut Hold| {
                {{probe}}
                h.out = cold.clone();
            }),
        },
    ];
    let mut h = Hold { out: String::new() };
    let run = pick_run(tab, "hot");
    {{layer "tsel"}}run(&mut h);
    Effects::new().tab({{layer "tread"}}&h.out);
}
