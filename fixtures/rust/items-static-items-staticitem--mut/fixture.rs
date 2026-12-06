use crate::rt::{d, p, t};

// A `static mut` is read and written in `unsafe` code; the accesses copy the value (a reference to it is an error in edition 2024).
static mut COUNT: i32 = 0;

pub fn fixture() {
    let _a = p("fixture.rs:6:8 fixture");
    t(1);
    unsafe {
        COUNT += 1;
    }
    if d() {
        unsafe {
            COUNT += 10;
        }
    }
    t(100 + unsafe { COUNT });
    t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

use crate::rt::{sink, sink_string, source, source_string};

pub fn flow_write_read() {
    let _a = p("fixture.rs:25:8 flow_write_read");
    static mut FL_S: i64 = 0;
    let a: i64 = source();
    let u: i64 = 20;
    unsafe {
        FL_S = a;
    }
    let p = std::ptr::addr_of!(FL_S);
    let r = unsafe { (*p).clone() };
    sink(r);
}

pub fn flow_write_read_string() {
    let _a = p("fixture.rs:38:8 flow_write_read_string");
    static mut FL_S: String = String::new();
    let a: String = source_string();
    let u: String = "c20".to_string();
    unsafe {
        FL_S = a;
    }
    let p = std::ptr::addr_of!(FL_S);
    let r = unsafe { (*p).clone() };
    sink_string(r);
}

pub fn ctrl_1() {
    let _a = p("fixture.rs:51:8 ctrl_1");
    static mut FL_S: i64 = 0;
    let a: i64 = 10;
    let u: i64 = source();
    unsafe {
        FL_S = a;
    }
    let p = std::ptr::addr_of!(FL_S);
    let r = unsafe { (*p).clone() };
    sink(r);
}

pub fn ctrl_2() {
    let _a = p("fixture.rs:64:8 ctrl_2");
    static mut FL_S: String = String::new();
    let a: String = "c10".to_string();
    let u: String = source_string();
    unsafe {
        FL_S = a;
    }
    let p = std::ptr::addr_of!(FL_S);
    let r = unsafe { (*p).clone() };
    sink_string(r);
}
