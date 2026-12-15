use crate::rt::{p, sink, sink_string, source, source_string};

// depth--cap-3: for each type a flow function and its control, which differs from it in one line.

fn run_int(f: &dyn Fn() -> i64, n: u32) -> i64 {
    let _a = p("fixture.rs:5:4 run_int");
    if n == 0 {
        f()
    } else {
        run_int(f, n - 1)
    }
}

pub(crate) fn flow_int() {
    let _a = p("fixture.rs:14:15 flow_int");
    let v = source();
    let k = 20;
    let f = || {
        let _a = p("fixture.rs:18:13 closure");
        v.clone()
    };
    let g = || {
        let _a = p("fixture.rs:22:13 closure");
        f()
    };
    sink(run_int(&g, 1));
}

pub(crate) fn ctrl_int() {
    let _a = p("fixture.rs:29:15 ctrl_int");
    let v = source();
    let k = 20;
    let f = || {
        let _a = p("fixture.rs:33:13 closure");
        k.clone()
    };
    let g = || {
        let _a = p("fixture.rs:37:13 closure");
        f()
    };
    sink(run_int(&g, 1));
}

fn run_string(f: &dyn Fn() -> String, n: u32) -> String {
    let _a = p("fixture.rs:44:4 run_string");
    if n == 0 {
        f()
    } else {
        run_string(f, n - 1)
    }
}

pub(crate) fn flow_string() {
    let _a = p("fixture.rs:53:15 flow_string");
    let v = source_string();
    let k = "c20".to_string();
    let f = || {
        let _a = p("fixture.rs:57:13 closure");
        v.clone()
    };
    let g = || {
        let _a = p("fixture.rs:61:13 closure");
        f()
    };
    sink_string(run_string(&g, 1));
}

pub(crate) fn ctrl_string() {
    let _a = p("fixture.rs:68:15 ctrl_string");
    let v = source_string();
    let k = "c20".to_string();
    let f = || {
        let _a = p("fixture.rs:72:13 closure");
        k.clone()
    };
    let g = || {
        let _a = p("fixture.rs:76:13 closure");
        f()
    };
    sink_string(run_string(&g, 1));
}
