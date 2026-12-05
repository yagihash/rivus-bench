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
