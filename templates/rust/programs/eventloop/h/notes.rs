// notes: the handlers of the text events.
use crate::mw::Out;
use crate::queue::Event;
use crate::session::Session;

/// key remembers the text, and labels with it.
pub fn key(ev: &Event, s: &mut Session) -> Out {
    {{probe}}
    s.last = ev.text.clone();
    Out { code: 0, label: format!("key {}", ev.text) }
}

/// fallback is the second handler of the key events: it forgets the text.
pub fn fallback(_ev: &Event, s: &mut Session) -> Out {
    {{probe}}
    s.last = String::from("none");
    Out { code: 0, label: String::from("fallback") }
}

/// other keeps the text in a list and labels with its first element; the text is then overwritten in `last`.
pub fn other(ev: &Event, s: &mut Session) -> Out {
    {{probe}}
    s.others.push(ev.text.clone());
    s.last = ev.text.clone();
    s.last = String::from("other");
    Out { code: 0, label: s.others[0].clone() }
}
