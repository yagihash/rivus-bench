// Stands in for a generated fixture in rt_test.go: the driver main of a fixture.
#[path = "../src/rt.rs"]
#[allow(dead_code)]
mod rt;
use rt::{d, t};

fn fixture() {
    t(1);
    if d() {
        t(2);
    } else {
        t(3);
    }
    if d() {
        panic!("boom");
    }
    t(4);
}

fn main() {
    let args: Vec<String> = std::env::args().skip(1).collect();
    match rt::driver(&args, &fixture) {
        Ok(s) => println!("{s}"),
        Err(e) => {
            eprintln!("{e}");
            std::process::exit(1);
        }
    }
}
