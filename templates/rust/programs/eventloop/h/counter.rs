// counter: the handlers of the number events. `s.total` goes through the Deref of the session.
use crate::mw::Out;
use crate::queue::Event;
use crate::session::Session;

/// class is the class of a click: every number gets the same one.
fn class(n: i64) -> i64 {
    {{probe}}
    match n {
        0 => 2,
        _ => 2,
    }
}

/// click adds the number to the total.
pub fn click(ev: &Event, s: &mut Session) -> Out {
    {{probe}}
    s.total += ev.n;
    s.clicks += 1;
    Out { code: class(ev.n), label: String::from("click") }
}

/// tick adds to the ticks, and sets the alarm for a big number; an alarm is code 9 from then on.
pub fn tick(ev: &Event, s: &mut Session) -> Out {
    {{probe}}
    s.ticks += ev.n;
    if ev.n > 100 {
        s.alarm = true;
    }
    let label = if ev.n == 4242 { format!("{}", ev.n) } else { format!("{}tick", s.prefix) };
    Out { code: if s.alarm { 9 } else { 0 }, label }
}
