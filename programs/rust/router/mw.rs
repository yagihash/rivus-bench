// mw: the router, the middleware and the handlers.
use crate::types::{Ctx, Handler, Hold, Named, Middleware, Req, Resp, Shared};

/// chain wraps h in the middleware, the first of which is the outermost.
pub fn chain(mut h: Handler, ms: Vec<Middleware>) -> Handler {
    
    for m in ms.iter().rev() {
        h = m(h);
    }
    h
}

/// run calls a handler.
fn run(h: &Handler, c: &mut Ctx, r: &Req) -> Result<Resp, String> {
    
    h(c, r)
}

/// Router matches the path against a table, in order: "/x" is exact, and "/x/:id" takes the rest of the path as the parameter id.
pub struct Router {
    routes: Vec<(String, Handler)>,
}

impl Router {
    pub fn handler(self) -> Handler {
        
    Box::new(move |c: &mut Ctx, r: &Req| -> Result<Resp, String> {
        
        self.serve(c, r)
    })
}

fn serve(&self, c: &mut Ctx, r: &Req) -> Result<Resp, String> {
    
    for (pat, h) in self.routes.iter() {
        let wild = pat.ends_with(":id");
        let pre = if wild { &pat[..pat.len() - 3] } else { &pat[..] };
        if *pat == r.path || wild && r.path.starts_with(pre) {
            if wild {
                c.set("id", &r.path[pre.len()..]);
            }
            return run(h, c, r);
        }
    }
    Ok(Resp { status: 404, text: String::from("no route") })
}
}

pub fn handle(h: &Handler, r: &Req) -> Resp {
    
h(&mut Ctx::new(), r).unwrap_or(Resp { status: 500, text: String::from("fatal") })
}

/// redact hides a token: the log gets stars, whatever the token was.
fn redact(_tok: &str) -> String {
    
String::from("***")
}

/// Tail writes the access line when the log layer is left: a Drop, as a deferred call is.
struct Tail {
out: Shared,
line: String,
}

impl Drop for Tail {
fn drop(&mut self) {
    
    self.out.borrow_mut().log(&self.line);
}
}

/// log_mw writes the access line and the size of the response after the inner layers have answered.
pub fn log_mw(out: &Shared) -> Middleware {
    
    let out = out.clone();
    Box::new(move |next: Handler| -> Handler {
    
    let out = out.clone();
    Box::new(move |c: &mut Ctx, r: &Req| -> Result<Resp, String> {
        
        let mut tail = Tail { out: out.clone(), line: String::new() };
        let resp = next(c, r)?;
        let user = c.get("user");
        let tok = c.get("tok");
        tail.line = format!("{} {} {} {}", r.path, resp.status, user, redact(&tok));
        out.borrow_mut().metric(resp.text.len() as i64);
        Ok(resp)
    })
    })
}

/// auth_mw lets the request through when the client is known; else it answers 401 itself and the inner layers never see the request.
pub fn auth_mw(ok: bool, out: &Shared) -> Middleware {
    
    let out = out.clone();
    Box::new(move |next: Handler| -> Handler {
    
    let out = out.clone();
    Box::new(move |c: &mut Ctx, r: &Req| -> Result<Resp, String> {
        
        if !ok {
            out.borrow_mut().err(&format!("unauthorized: {} from {}", r.token, r.header));
            return Ok(Resp { status: 401, text: String::from("denied") });
        }
        c.set("user", &r.header);
        c.set("tok", &r.token);
        next(c, r)
    })
    })
}

/// limit_mw refuses the request when the client has used its quota, and else adds what is left to the text of the response.
pub fn limit_mw(used: i64, max: i64) -> Middleware {
    
    Box::new(move |next: Handler| -> Handler {
    
    Box::new(move |c: &mut Ctx, r: &Req| -> Result<Resp, String> {
        
        if used + 1 > max {
            return Ok(Resp { status: 429, text: format!("slow down {}", used) });
        }
        let mut resp = next(c, r)?;
        resp.text.push_str(&format!(" left={}", max - used));
        Ok(resp)
    })
    })
}

/// recover_mw answers 500 when an inner layer fails, and reports what failed.
pub fn recover_mw(out: &Shared) -> Middleware {
    
    let out = out.clone();
    Box::new(move |next: Handler| -> Handler {
    
    let out = out.clone();
    Box::new(move |c: &mut Ctx, r: &Req| -> Result<Resp, String> {
        
        let res = next(c, r);
        if let Err(f) = &res {
            out.borrow_mut().err(f);
            return Ok(Resp { status: 500, text: String::from("internal") });
        }
        res
    })
    })
}

/// user answers /users/:id with the user of the request and the id; the body is echoed. A handler may fail, and then recover answers.
fn user(c: &mut Ctx, r: &Req) -> Result<Resp, String> {
    
    if d() {
        return Err(r.body.clone());
    }
    Ok(Resp { status: 200, text: format!("user {} id {} body {}", c.get("user"), c.get("id"), r.body) })
}

/// health answers /health, and forgets who asked.
fn health(c: &mut Ctx, _r: &Req) -> Result<Resp, String> {
    
    c.set("user", "-");
    Ok(Resp { status: 200, text: String::from("ok") })
}

pub fn routes() -> Router {
    
    Router { routes: vec![("/health".to_string(), Box::new(health)), ("/users/:id".to_string(), Box::new(user))] }
}

/// pick_run wraps the table's handlers in a middleware closure and returns the one called name; no such name gives a handler that does nothing.
pub fn pick_run(tab: Vec<Named>, name: &str) -> Box<dyn Fn(&mut Hold)> {
    
    for e in tab {
        if e.name == name {
            let next = e.run;
            return Box::new(move |h: &mut Hold| {
                
                next(h);
            });
        }
    }
    Box::new(|h: &mut Hold| {
        
        h.out = String::new();
    })
}
