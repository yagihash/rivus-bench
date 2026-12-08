// dispatch: the table of handlers is a Vec of (name, handler). Which handler fires is d(): a name can have two, and a filter can let neither fire.
use crate::mw::{Handler, Out};
use crate::queue::{Event, Queue};
use crate::session::Session;

/// Dispatch is the table.
pub struct Dispatch {
    table: Vec<(&'static str, Handler)>,
}

impl Dispatch {
    pub fn new() -> Dispatch {
        {{probe}}
        Dispatch { table: Vec::new() }
    }

    /// on adds a handler at the end of the table.
    pub fn on(&mut self, name: &'static str, h: Handler) {
        {{probe}}
        self.table.push((name, h));
    }

    /// fire runs the first handler of the event's name that d() lets fire, and returns None when none does.
    pub fn fire(&mut self, ev: &Event, s: &mut Session) -> Option<Out> {
        {{probe}}
        for (name, h) in self.table.iter_mut() {
            if *name == ev.name && d() {
                return Some(invoke(h, ev, s));
            }
        }
        None
    }
}

/// invoke calls a handler of the table.
fn invoke(h: &mut Handler, ev: &Event, s: &mut Session) -> Out {
    {{probe}}
    h(ev, s)
}

/// run takes the events of the queue in order; an answer goes to the effects, and every event is logged with its session id.
pub fn run(q: Queue, t: &mut Dispatch, s: &mut Session) {
    {{probe}}
    for ev in q {
        if let Some(out) = t.{{layer "fire"}}fire(&ev, s) {
            s.fx.label(&out.label);
            s.fx.code(out.code);
        }
        let line = format!("#{} {}", s.id, ev);
        s.fx.log(&line);
    }
    s.fx.total(s.total);
}
