// pubsub: the one producer, which runs on its own thread, and the loop that drains what it sends.
use crate::bus::{Bus, Event};
use std::sync::mpsc::{Receiver, Sender};

/// publish is the one producer: it sends the events one by one on tx, and tx is dropped after the last.
pub fn publish(tx: Sender<Event>, evs: Vec<Event>) {
    
    for ev in evs {
        tx.send(ev).unwrap();
    }
}

/// drain takes the events from rx in order with a blocking recv until the producer has dropped its sender, and gives each to the bus;
/// an event that no subscriber took goes to dead.
pub fn drain(b: &Bus, rx: &Receiver<Event>, dead: &mut dyn FnMut(&Event)) {
    
    while let Ok(ev) = rx.recv() {
        let n = b.dispatch(&ev);
        if n == 0 {
            dead(&ev);
        }
    }
}
