// A router with a middleware chain: the request goes down through next, the response comes back up through the return values,
// and a per-request bag carries values between the layers.
use crate::effects::Effects;
use crate::mw::{auth_mw, chain, handle, limit_mw, log_mw, pick_run, recover_mw, routes};
use crate::types::{Hold, Named, Req, Shared};
use std::cell::RefCell;
use std::rc::Rc;

/// serve builds the router and the chain, handles one request and writes the response.
fn serve(ok: bool, used: i64, path: &str) {
    
    let e: Shared = Rc::new(RefCell::new(Effects::new()));
    let h = chain(routes().handler(), vec![recover_mw(&e), log_mw(&e), auth_mw(ok, &e), limit_mw(used, 100)]);
    let req = Req {
        path: path.to_string(),
        header: source_string_at("s-hdr"),
        body: source_string_at("s-body"),
        token: source_string_at("s-tok"),
    };
    let resp = handle(&h, &req);
    e.borrow_mut().respond(&resp);
}

/// rt_ok is a user request that passes the auth; its handler may fail.
pub fn rt_ok() {
    
    serve(true, 0, &format!("/users/{}", source_string_at("s-id")));
}

/// rt_deny is a user request that the auth refuses.
pub fn rt_deny() {
    
    serve(false, 0, "/users/7");
}

/// rt_limit is a health request of a client whose quota is the source; its handler overwrites the user.
pub fn rt_limit() {
    
    serve(true, source_at("s-n"), "/health");
}

/// rt_table builds a table of two handlers that each write a captured value, and calls the one named "hot" through the middleware closure.
pub fn rt_table() {
    
    let hot = source_string_at("s-hot");
    let cold = source_string_at("s-cold");
    let tab = vec![
        Named {
            name: "hot",
            run: Box::new(move |h: &mut Hold| {
                
                h.out = hot.clone();
            }),
        },
        Named {
            name: "cold",
            run: Box::new(move |h: &mut Hold| {
                
                h.out = cold.clone();
            }),
        },
    ];
    let mut h = Hold { out: String::new() };
    let run = pick_run(tab, "hot");
    run(&mut h);
    Effects::new().tab(&h.out);
}
