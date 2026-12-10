// An event bus of the programs: one producer thread sends events on a channel, the bus hands them to the subscribers of their topic
// on the main thread, and the dead letters have their own writer.
use crate::bus::{Bus, Event, Func, Shared, Subscriber};
use crate::effects::Effects;
use crate::pubsub::{drain, publish};
use crate::subs::{redact, Auditor, LastSeen, Out};
use std::cell::RefCell;
use std::rc::Rc;
use std::sync::mpsc;

/// ev makes an event.
fn ev(topic: &str, n: i64, text: &str) -> Event {
    
    Event { topic: topic.to_string(), n, text: text.to_string() }
}

// The events of a day. Each has a source in its payload; the ghost one is for a topic that nobody subscribed to.
fn order() -> Event {
    
    ev("order", source_at("s-amt"), "")
}

fn login() -> Event {
    
    ev("login", 0, &source_string_at("s-user"))
}

fn note() -> Event {
    
    ev("note", 0, &source_string_at("s-note"))
}

fn ghost() -> Event {
    
    let topic = source_string_at("s-topic");
    ev(&topic, 0, "?")
}

/// run wires the subscribers, starts the producer of evs on a thread, and drains the events through the bus on this thread. A second
/// LastSeen listens to the logins only and nobody reads it.
fn run(evs: Vec<Event>, limit: i64) {
    
    let e = Rc::new(RefCell::new(Effects::new()));
    let mut b = Bus::new();
    let out: Rc<RefCell<dyn Out>> = e.clone();
    let aud = Rc::new(RefCell::new(Auditor { out, cap: limit }));
    let seen = Rc::new(RefCell::new(LastSeen::new()));
    let shadow = Rc::new(RefCell::new(LastSeen::new()));
    let em = e.clone();
    let count = Rc::new(RefCell::new(Func::new(Box::new(move |ev: &Event| {
        
        em.borrow_mut().publish(&format!("{}:{}/{}", ev.topic, ev.n, ev.text));
    }))));
    let mut note_sub: Shared = seen.clone();
    if d() {
        let inner = seen.clone();
        note_sub = Rc::new(RefCell::new(Func::new(Box::new(move |ev: &Event| {
            
            let masked = ev_with_text(ev, redact(&ev.text));
            inner.borrow_mut().handle(&masked);
        }))));
    }
    let en = e.clone();
    let note_line = Rc::new(RefCell::new(Func::new(Box::new(move |ev: &Event| {
        
        en.borrow_mut().publish(&format!("note:{}", redact(&ev.text)));
    }))));
    b.subscribe("order", aud.clone());
    b.subscribe("order", count.clone());
    b.subscribe("login", aud);
    b.subscribe("login", count);
    b.subscribe("login", shadow);
    b.subscribe("note", note_sub);
    b.subscribe("note", note_line);
    let (tx, rx) = mpsc::channel::<Event>();
    let producer = std::thread::spawn(move || {
        
        publish(tx, evs);
    });
    let ed = e.clone();
    let mut dead = |ev: &Event| {
        
        ed.borrow_mut().dead_letter(ev);
    };
    drain(&b, &rx, &mut dead);
    producer.join().unwrap();
    e.borrow_mut().finish();
    let last = seen.borrow().result();
    e.borrow_mut().last(&last);
}

/// ev_with_text is a copy of an event with another text.
fn ev_with_text(e: &Event, text: String) -> Event {
    
    Event { topic: e.topic.clone(), n: e.n, text }
}

// bus_run is a day with an order, a login, a note and a ghost event; the cap is out of reach.
pub fn bus_run() {
    
    run(vec![order(), login(), note(), ghost()], 5000);
}

// bus_cap is a day with two orders and a note, under a cap that is read.
pub fn bus_cap() {
    
    run(vec![order(), ev("order", 30, ""), note()], source_at("s-cap"));
}

// bus_note is a day with a login and a note that a later note replaces.
pub fn bus_note() {
    
    run(vec![login(), note(), ev("note", 0, "bye")], 5000);
}
