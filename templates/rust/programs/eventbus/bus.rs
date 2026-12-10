// bus: the events, the subscribers, and the bus that holds the subscribers in a Vec in the order they subscribed.
use std::cell::RefCell;
use std::rc::Rc;

/// Event is one message of the bus: the topic it is for, a number and a text.
#[derive(Clone)]
pub struct Event {
    pub topic: String,
    pub n: i64,
    pub text: String,
}

/// Subscriber takes the events of the topics it subscribed to.
pub trait Subscriber {
    fn handle(&mut self, ev: &Event);
}

/// Shared is a subscriber that the bus and its owner both hold.
pub type Shared = Rc<RefCell<dyn Subscriber>>;

/// Func makes a subscriber of a closure.
pub struct Func {
    f: Box<dyn FnMut(&Event)>,
}

impl Func {
    pub fn new(f: Box<dyn FnMut(&Event)>) -> Func {
        {{probe}}
        Func { f }
    }
}

impl Subscriber for Func {
    /// handle calls the closure.
    fn handle(&mut self, ev: &Event) {
        {{probe}}
        apply(&mut *self.f, ev);
    }
}

/// apply calls the closure it is given.
fn apply(f: &mut dyn FnMut(&Event), ev: &Event) {
    {{probe}}
    {{layer "adapt"}}f(ev);
}

/// Bus holds its subscribers in a Vec: an event goes to them in the order they subscribed.
pub struct Bus {
    subs: Vec<(&'static str, Shared)>,
}

impl Bus {
    pub fn new() -> Bus {
        {{probe}}
        Bus { subs: Vec::new() }
    }

    /// subscribe adds s to the subscribers of a topic.
    pub fn subscribe(&mut self, topic: &'static str, s: Shared) {
        {{probe}}
        self.subs.push((topic, s));
    }

    /// dispatch gives the event to each subscriber of its topic and returns how many there were.
    pub fn dispatch(&self, ev: &Event) -> usize {
        {{probe}}
        let mut n = 0;
        for (topic, sub) in self.subs.iter() {
            if *topic == ev.topic {
                sub.borrow_mut().{{layer "deliver"}}handle(ev);
                n += 1;
            }
        }
        n
    }
}
