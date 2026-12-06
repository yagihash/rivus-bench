use crate::rt::{d, p, t};

use std::sync::{Arc, Mutex};

// An `Arc<Mutex<_>>` is shared with a spawned thread, which locks it and changes it. The spawner joins the child before it locks,
// so one thread is alive at a time. The value goes with the last `Arc`, inside std's
// drop of the `Arc`: that is not a call the probe sees.
struct Counter {
    n: i32,
}

fn bump(c: &Mutex<Counter>) {
    let _a = p("fixture.rs:12:4 bump");
    t(10);
    if let Ok(mut g) = c.lock() {
        g.n += 1;
    }
}

pub fn fixture() {
    let _a = p("fixture.rs:20:8 fixture");
    t(1);
    let m = Mutex::new(Counter { n: 0 });
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:26:32 closure");
        bump(&theirs);
        t(11);
    });
    let _r = h.join();
    if d() {
        bump(&shared);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_mutex_store() {
    let _a = p("fixture.rs:42:8 flow_mutex_store");
    use std::sync::{Arc, Mutex};
    let x: i64 = source();
    let y: i64 = 20;
    let m = Mutex::new(0i64);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:50:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = *g2;
    sink(v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:63:8 ctrl_1");
    use std::sync::{Arc, Mutex};
    let x: i64 = 10;
    let y: i64 = source();
    let m = Mutex::new(0i64);
    let shared = Arc::new(m);
    let theirs = Arc::clone(&shared);
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:71:32 closure");
        let lk = theirs.lock();
        let mut g = lk.unwrap();
        *g = x;
    });
    let _r = h.join();
    let lk2 = shared.lock();
    let g2 = lk2.unwrap();
    let v = *g2;
    sink(v);
}
