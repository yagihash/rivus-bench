use crate::rt::{d, p, t};

use std::sync::mpsc;

// Two threads are alive at the same time: the spawner starts the second before it joins the first, so the order of their marks
// is the scheduler's. Each function stays on one thread, `d()` is called by the spawner only, and the spawner waits until a
// child has started (its channel message) before it spawns the next. The truth keeps the marks of each function and the calls;
// the run line says `nondeterministic`.
fn first(started: mpsc::Sender<()>) {
    let _a = p("fixture.rs:9:4 first");
    let _s = started.send(());
    t(10);
    t(11);
}

fn second(started: mpsc::Sender<()>) {
    let _a = p("fixture.rs:16:4 second");
    let _s = started.send(());
    t(20);
    t(21);
}

pub fn fixture() {
    let _a = p("fixture.rs:23:8 fixture");
    t(1);
    let ch = mpsc::channel();
    let tx = ch.0;
    let rx = ch.1;
    let tx2 = tx.clone();
    let a = std::thread::spawn(move || {
        let _a = p("fixture.rs:30:32 closure");
        first(tx);
    });
    let _w = rx.recv();
    let b = std::thread::spawn(move || {
        let _a = p("fixture.rs:35:32 closure");
        second(tx2);
    });
    let _w2 = rx.recv();
    if d() {
        t(2);
    }
    let _ra = a.join();
    let _rb = b.join();
    t(9);
}
