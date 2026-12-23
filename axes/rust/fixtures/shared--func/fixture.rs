use crate::rt::{p, sink, sink_string, source, source_string};

// shared--func: for each type a flow function and its control, which differs from it in one line.

thread_local! {
    #[allow(non_upper_case_globals)]
    static a_int: std::cell::RefCell<i64> = std::cell::RefCell::new(20);
    #[allow(non_upper_case_globals)]
    static b_int: std::cell::RefCell<i64> = std::cell::RefCell::new(30);
}

fn store_int(v: i64) {
    let _a = p("fixture.rs:12:4 store_int");
    a_int.with(|c| {
        let _a = p("fixture.rs:14:16 closure");
        *c.borrow_mut() = v;
    });
}

fn load_a_int() -> i64 {
    let _a = p("fixture.rs:20:4 load_a_int");
    a_int.with(|c| {
        let _a = p("fixture.rs:22:16 closure");
        c.borrow().clone()
    })
}

fn load_b_int() -> i64 {
    let _a = p("fixture.rs:28:4 load_b_int");
    b_int.with(|c| {
        let _a = p("fixture.rs:30:16 closure");
        c.borrow().clone()
    })
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:36:15 flow_int");
    store_int(source());
    sink(load_a_int());
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:42:15 ctrl_int");
    store_int(source());
    sink(load_b_int());
}

thread_local! {
    #[allow(non_upper_case_globals)]
    static a_string: std::cell::RefCell<String> = std::cell::RefCell::new("c20".to_string());
    #[allow(non_upper_case_globals)]
    static b_string: std::cell::RefCell<String> = std::cell::RefCell::new("c30".to_string());
}

fn store_string(v: String) {
    let _a = p("fixture.rs:55:4 store_string");
    a_string.with(|c| {
        let _a = p("fixture.rs:57:19 closure");
        *c.borrow_mut() = v;
    });
}

fn load_a_string() -> String {
    let _a = p("fixture.rs:63:4 load_a_string");
    a_string.with(|c| {
        let _a = p("fixture.rs:65:19 closure");
        c.borrow().clone()
    })
}

fn load_b_string() -> String {
    let _a = p("fixture.rs:71:4 load_b_string");
    b_string.with(|c| {
        let _a = p("fixture.rs:73:19 closure");
        c.borrow().clone()
    })
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:79:15 flow_string");
    store_string(source_string());
    sink_string(load_a_string());
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:85:15 ctrl_string");
    store_string(source_string());
    sink_string(load_b_string());
}
