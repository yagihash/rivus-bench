// queue: the ordered source of the loop. The frames of a fake connection become events, in the order they were pushed.
use crate::fakes_conn::{Conn, Frame};

/// Event is what a handler gets: the name of its kind, a number and a text.
pub struct Event {
    pub name: &'static str,
    pub n: i64,
    pub text: String,
}

impl From<Frame> for Event {
    fn from(f: Frame) -> Event {
        {{probe}}
        let name = match f.kind {
            1 => "click",
            2 => "key",
            3 => "tick",
            _ => "other",
        };
        Event { name, n: f.n, text: f.text }
    }
}

/// The text of an event in the log: format! calls it.
impl std::fmt::Display for Event {
    fn fmt(&self, f: &mut std::fmt::Formatter) -> std::fmt::Result {
        {{probe}}
        write!(f, "{}:{}", self.name, self.n)
    }
}

/// Queue is the fake source: a for loop over it takes the events until the connection has no frame.
pub struct Queue {
    src: Conn,
}

impl Queue {
    pub fn new(src: Conn) -> Queue {
        {{probe}}
        Queue { src }
    }
}

impl Iterator for Queue {
    type Item = Event;

    fn next(&mut self) -> Option<Event> {
        {{probe}}
        self.src.read().map(Event::from)
    }
}
