// subs: the subscribers of the bus.
use crate::bus::{Event, Subscriber};
use std::cell::RefCell;
use std::rc::Rc;

/// Out is where the subscribers put what they did: the effects give it the fake writes.
pub trait Out {
    fn audit(&mut self, ev: &Event);
    fn reject(&mut self, topic: &str);
}

/// Auditor writes an audit row for each event it gets, unless the number of the event is above its cap.
pub struct Auditor {
    pub out: Rc<RefCell<dyn Out>>,
    pub cap: i64,
}

impl Subscriber for Auditor {
    /// handle audits the event, or rejects it.
    fn handle(&mut self, ev: &Event) {
        
        if ev.n > self.cap {
            self.out.borrow_mut().reject(&ev.topic);
            return;
        }
        self.out.borrow_mut().audit(ev);
    }
}

/// LastSeen keeps the text of the last event it got.
pub struct LastSeen {
    val: String,
}

impl LastSeen {
    pub fn new() -> LastSeen {
        
        LastSeen { val: String::new() }
    }

    /// result is the text of the last event.
    pub fn result(&self) -> String {
        
        self.val.clone()
    }
}

impl Subscriber for LastSeen {
    /// handle stores the text.
    fn handle(&mut self, ev: &Event) {
        
        self.val = ev.text.clone();
    }
}

/// redact hides a text: what it returns does not depend on the text, except that an empty one stays empty.
pub fn redact(s: &str) -> String {
    
    if s.is_empty() {
        return String::new();
    }
    String::from("***")
}
