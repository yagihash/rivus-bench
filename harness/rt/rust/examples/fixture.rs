// Stands in for a generated fixture in rt_test.go: the driver main of a fixture, as it is
// after take-truth wrapped it (`.guard()` is added in a temporary copy only).
#[path = "../src/rt.rs"]
#[allow(dead_code)]
mod rt;
use rt::{d, p, sink, source, t};

fn add(a: i32) -> i32 {
    let _a = p("fixture.rs:8:4 add").guard();
    a + 1
}

fn fixture() {
    let _a = p("fixture.rs:13:4 fixture").guard();
    t(1);
    if d() {
        t(2);
    } else {
        t(3);
    }
    add(1);
    let mut l = [3, 1];
    l.sort_by(|a, b| {
        let _a = p("fixture.rs:24:16 closure").guard();
        a.cmp(b)
    });
    if d() {
        panic!("boom");
    }
    t(4);
}

// A value-flow variant (§4): the sink sees the source on one decision, a constant on the other.
fn flow_if() {
    let x = if rt::d() { source() & 20 } else { 10 };
    sink(x);
}

fn main() {
    let args: Vec<String> = std::env::args().skip(1).collect();
    match rt::driver_flows(&args, "fixture.rs", &fixture, &[("flow_if", &flow_if)]) {
        Ok(s) => println!("{s}"),
        Err(e) => {
            eprintln!("{e}");
            std::process::exit(1);
        }
    }
}
