use crate::rt::{d, p, t};

// One thread is alive at a time: the spawner joins the child before it goes on. std runs `child` on the new thread and the
// source calls it nowhere: an implicit call, made at the spawn.
fn child() -> i32 {
    let _a = p("fixture.rs:5:4 child");
    t(10);
    1
}

fn child_panics() -> i32 {
    let _a = p("fixture.rs:11:4 child_panics");
    t(11);
    panic!("child failed");
}

pub fn fixture() {
    let _a = p("fixture.rs:17:8 fixture");
    t(1);
    let h = std::thread::spawn(child);
    let r = h.join();
    if r.is_ok() {
        t(2);
    }
    if d() {
        // a child that panics: join gives Err, and the child's marks up to the panic are in the run
        let h2 = std::thread::spawn(child_panics);
        let r2 = h2.join();
        if r2.is_err() {
            t(3);
        }
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_spawn_join() {
    let _a = p("fixture.rs:40:8 flow_spawn_join");
    let x: i64 = source();
    let y: i64 = 20;
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:44:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn flow_spawn_join_string() {
    let _a = p("fixture.rs:53:8 flow_spawn_join_string");
    let x: String = source_string();
    let y: String = "c20".to_string();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:57:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:66:8 ctrl_1");
    let x: i64 = 10;
    let y: i64 = source();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:70:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink(v);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:79:8 ctrl_2");
    let x: String = "c10".to_string();
    let y: String = source_string();
    let h = std::thread::spawn(move || {
        let _a = p("fixture.rs:83:32 closure");
        x.clone()
    });
    let r = h.join();
    let v = r.unwrap();
    sink_string(v);
}
