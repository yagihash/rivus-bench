use crate::rt::{d, p, t};

// An iterator written in the fixture: for calls its next, which the truth sees.
struct Count {
    n: u32,
}

impl Iterator for Count {
    type Item = u32;
    fn next(&mut self) -> Option<u32> {
        let _a = p("fixture.rs:10:8 next");
        t(10);
        if self.n < 2 {
            self.n += 1;
            return Some(self.n);
        }
        None
    }
}

// A collection written in the fixture: for calls its into_iter.
struct Bag;

impl IntoIterator for Bag {
    type Item = u32;
    type IntoIter = Count;
    fn into_iter(self) -> Count {
        let _a = p("fixture.rs:27:8 into_iter");
        t(11);
        Count { n: 0 }
    }
}

// A function of the fixture that an iterator of std calls from its next.
fn double(y: &u32) -> u32 {
    let _a = p("fixture.rs:35:4 double");
    t(12);
    y * 2
}

pub fn fixture() {
    let _a = p("fixture.rs:41:8 fixture");
    t(1);
    for x in 0..2 {
        t(2);
        if d() {
            t(3);
        }
    }
    let v = vec![1, 2];
    for x in v {
        t(4);
    }
    for x in Bag {
        t(5);
    }
    let w = vec![3, 4];
    let m = w.iter();
    for x in m.map(double) {
        t(6);
    }
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, source};

pub fn flow_for_first() {
    let _a = p("fixture.rs:69:8 flow_for_first");
    let arr: [i64; 2] = [source(), 20];
    let mut x: i64 = 30;
    let _u: i64 = 40;
    for v in arr {
        x += &v;
    }
    sink(x);
}

pub fn flow_for_second() {
    let _a = p("fixture.rs:80:8 flow_for_second");
    let arr: [i64; 2] = [10, source()];
    let mut x: i64 = 30;
    let _u: i64 = 40;
    for v in arr {
        x += &v;
    }
    sink(x);
}

pub fn flow_for_init() {
    let _a = p("fixture.rs:91:8 flow_for_init");
    let arr: [i64; 2] = [10, 20];
    let mut x: i64 = source();
    let _u: i64 = 40;
    for v in arr {
        x += &v;
    }
    sink(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:102:8 ctrl_1");
    let arr: [i64; 2] = [10, 20];
    let mut x: i64 = 30;
    let _u: i64 = source();
    for v in arr {
        x += &v;
    }
    sink(x);
}
