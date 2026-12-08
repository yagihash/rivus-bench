// mw: middleware. Each one takes a handler and returns a handler that wraps it, so a handler is a closure in a closure in a closure.
use crate::queue::Event;
use crate::session::Session;

/// Out is what a handler answers: a code and a label for the effects.
pub struct Out {
    pub code: i64,
    pub label: String,
}

/// Handler is a boxed FnMut: it takes the event and the state of the session.
pub type Handler = Box<dyn FnMut(&Event, &mut Session) -> Out>;

/// count counts the events that reach the handler, and keeps the count in the session.
pub fn count(mut next: Handler) -> Handler {
    {{probe}}
    let mut seen = 0;
    Box::new(move |ev: &Event, s: &mut Session| -> Out {
        {{probe}}
        seen += 1;
        s.seen = seen;
        next(ev, s)
    })
}

/// guard turns the events with a number above the limit away.
pub fn guard(limit: i64, mut next: Handler) -> Handler {
    {{probe}}
    Box::new(move |ev: &Event, s: &mut Session| -> Out {
        {{probe}}
        if ev.n > limit {
            return Out { code: 2, label: String::from("limit") };
        }
        {{layer "next"}}next(ev, s)
    })
}

/// trim hands the handler a copy of the event with its text trimmed.
pub fn trim(mut next: Handler) -> Handler {
    {{probe}}
    Box::new(move |ev: &Event, s: &mut Session| -> Out {
        {{probe}}
        let t = Event { name: ev.name, n: ev.n, text: ev.text.trim().to_string() };
        next(&t, s)
    })
}
