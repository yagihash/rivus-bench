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

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_for_first() {
    let _a = p("fixture.rs:69:8 flow_for_first");
    let a: i64 = source();
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let mut x: i64 = 30;
    let _u: i64 = 40;
    for v in arr {
        x += &v;
    }
    sink(x);
}

pub fn flow_for_second() {
    let _a = p("fixture.rs:82:8 flow_for_second");
    let a: i64 = 10;
    let b: i64 = source();
    let arr: [i64; 2] = [a, b];
    let mut x: i64 = 30;
    let _u: i64 = 40;
    for v in arr {
        x += &v;
    }
    sink(x);
}

pub fn flow_for_init() {
    let _a = p("fixture.rs:95:8 flow_for_init");
    let a: i64 = 10;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let mut x: i64 = source();
    let _u: i64 = 40;
    for v in arr {
        x += &v;
    }
    sink(x);
}

pub fn flow_for_first_string() {
    let _a = p("fixture.rs:108:8 flow_for_first_string");
    let a: String = source_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let mut x: String = "c30".to_string();
    let _u: String = "c40".to_string();
    for v in arr {
        x += &v;
    }
    sink_string(x);
}

pub fn flow_for_second_string() {
    let _a = p("fixture.rs:121:8 flow_for_second_string");
    let a: String = "c10".to_string();
    let b: String = source_string();
    let arr: [String; 2] = [a, b];
    let mut x: String = "c30".to_string();
    let _u: String = "c40".to_string();
    for v in arr {
        x += &v;
    }
    sink_string(x);
}

pub fn flow_for_init_string() {
    let _a = p("fixture.rs:134:8 flow_for_init_string");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let mut x: String = source_string();
    let _u: String = "c40".to_string();
    for v in arr {
        x += &v;
    }
    sink_string(x);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:147:8 ctrl_1");
    let a: i64 = 10;
    let b: i64 = 20;
    let arr: [i64; 2] = [a, b];
    let mut x: i64 = 30;
    let _u: i64 = source();
    for v in arr {
        x += &v;
    }
    sink(x);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:160:8 ctrl_2");
    let a: String = "c10".to_string();
    let b: String = "c20".to_string();
    let arr: [String; 2] = [a, b];
    let mut x: String = "c30".to_string();
    let _u: String = source_string();
    for v in arr {
        x += &v;
    }
    sink_string(x);
}
